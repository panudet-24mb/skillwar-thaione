"""ThaiOne card OCR service: OpenThai2.2-OCR-Text (CPU) + the ID card parser.

POST /read-card  multipart file=<jpg|png>  -> card_parser.CardResult as JSON
GET  /health

Images are read in memory and never written to disk. Card data is logged only when OCR_DEBUG=1
(it contains personal data; never enable it in production).
"""

from __future__ import annotations

import logging
import os
import sys
import threading
from pathlib import Path

import cv2
import numpy as np
from fastapi import FastAPI, File, HTTPException, UploadFile
from fastapi.concurrency import run_in_threadpool

from card_parser import parse_card

MODEL_DIR = Path(os.environ.get("OPENTHAI_MODEL_DIR", Path(__file__).parent / "models" / "OpenThai2.2-OCR-Text"))
MAX_BYTES = 8 * 1024 * 1024
CONCURRENCY = int(os.environ.get("OCR_CONCURRENCY", "2"))
DEBUG = os.environ.get("OCR_DEBUG") == "1"

log = logging.getLogger("ocr")
logging.basicConfig(level=logging.INFO)

app = FastAPI(title="ThaiOne card OCR")
_slots = threading.BoundedSemaphore(CONCURRENCY)
_engine = None
_engine_lock = threading.Lock()


def engine():
    global _engine
    with _engine_lock:
        if _engine is None:
            if not (MODEL_DIR / "det.onnx").exists():
                raise RuntimeError(f"OpenThai model not found in {MODEL_DIR}")
            sys.path.insert(0, str(MODEL_DIR))
            from runtime.line_engine import LineOCR  # noqa: PLC0415 (model ships its runtime)

            _engine = LineOCR(str(MODEL_DIR), threads=1)
        return _engine


def _read_lines(image: np.ndarray) -> list[str]:
    with _slots:
        result = engine().read(image)
    lines = result.get("lines") or []
    if lines:
        return [l["text"] for l in lines if l.get("text")]
    return [t for t in str(result.get("text", "")).splitlines() if t.strip()]


@app.get("/health")
def health():
    return {"ok": (MODEL_DIR / "det.onnx").exists(), "engine": "OpenThai2.2-OCR-Text", "model_dir": str(MODEL_DIR)}


@app.post("/read-card")
async def read_card(file: UploadFile = File(...)):
    data = await file.read(MAX_BYTES + 1)
    if len(data) > MAX_BYTES:
        raise HTTPException(413, "ไฟล์ภาพใหญ่เกิน 8 MB")
    image = cv2.imdecode(np.frombuffer(data, np.uint8), cv2.IMREAD_COLOR)
    if image is None:
        raise HTTPException(400, "อ่านไฟล์ภาพไม่ได้")
    try:
        lines = await run_in_threadpool(_read_lines, image)
    except RuntimeError as err:
        log.error("ocr engine: %s", err)
        raise HTTPException(503, "ระบบอ่านบัตรยังไม่พร้อม") from err
    result = parse_card(lines)
    if DEBUG:
        log.info("ocr lines=%s result=%s", lines, result.to_dict())
    return result.to_dict()


@app.on_event("startup")
def warm_up():
    # Load the model once at start so the first scan is not slow.
    try:
        engine()
        log.info("OpenThai engine loaded from %s", MODEL_DIR)
    except Exception as err:  # noqa: BLE001
        log.error("OpenThai engine failed to load: %s", err)
