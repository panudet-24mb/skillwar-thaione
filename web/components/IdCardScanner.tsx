"use client";

/**
 * Scans the front of a Thai ID card with the browser camera and signs in (or registers).
 * Phase 1 of card-ocr-camera-portable-spec.md: guide frame, auto-capture when steady,
 * a burst of 3 shots sorted by sharpness, OCR on the server (OpenThai2.2). No scan button.
 */

import { useCallback, useEffect, useRef, useState } from "react";
import { api, errorMessage, type IdCardScan } from "@/lib/api";
import {
  BURST_COUNT,
  BURST_GAP_MS,
  CHANGED_MIN,
  CROP_PAD,
  photoRegion,
  POLL_MS,
  RETRY_GAP_MS,
  SAMPLE_H,
  SAMPLE_W,
  guideRect,
  maxTileDiff,
  sharpness,
  trackSteady,
  type Rect,
  type SteadyState,
} from "@/lib/cardCapture";

type Phase = "starting" | "waiting" | "holding" | "reading" | "notice" | "error" | "done";

const NOTICE_MIN_MS = 2500;
const SNAPSHOT_MIN_MS = 700;
const SLOW_MS = 4000;
const OUT_W = 1400;
const BLUR_RATIO = 0.7;

const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms));

/** Grey 96x60 sample of the guide area, scaled in two steps to avoid aliasing (spec 4 step 6). */
function sampleGuide(video: HTMLVideoElement, rect: Rect, mid: HTMLCanvasElement, small: HTMLCanvasElement): Uint8ClampedArray {
  mid.width = SAMPLE_W * 4;
  mid.height = SAMPLE_H * 4;
  const m = mid.getContext("2d", { willReadFrequently: true })!;
  m.imageSmoothingQuality = "high";
  m.drawImage(video, rect.x, rect.y, rect.w, rect.h, 0, 0, mid.width, mid.height);
  small.width = SAMPLE_W;
  small.height = SAMPLE_H;
  const s = small.getContext("2d", { willReadFrequently: true })!;
  s.imageSmoothingQuality = "high";
  s.drawImage(mid, 0, 0, SAMPLE_W, SAMPLE_H);
  const rgba = s.getImageData(0, 0, SAMPLE_W, SAMPLE_H).data;
  const grey = new Uint8ClampedArray(SAMPLE_W * SAMPLE_H);
  for (let i = 0; i < grey.length; i++) grey[i] = (rgba[i * 4] * 299 + rgba[i * 4 + 1] * 587 + rgba[i * 4 + 2] * 114) / 1000;
  return grey;
}

/** Crop of the guide area, padded 8% so text at the edge is not cut (spec 4.1). */
function cropCanvas(video: HTMLVideoElement, rect: Rect): HTMLCanvasElement {
  const padX = rect.w * CROP_PAD;
  const padY = rect.h * CROP_PAD;
  const sx = Math.max(0, rect.x - padX);
  const sy = Math.max(0, rect.y - padY);
  const sw = Math.min(video.videoWidth - sx, rect.w + padX * 2);
  const sh = Math.min(video.videoHeight - sy, rect.h + padY * 2);
  const c = document.createElement("canvas");
  c.width = Math.min(OUT_W, Math.round(sw));
  c.height = Math.round((c.width * sh) / sw);
  c.getContext("2d")!.drawImage(video, sx, sy, sw, sh, 0, 0, c.width, c.height);
  return c;
}

function toJpeg(c: HTMLCanvasElement): Promise<Blob> {
  return new Promise((resolve, reject) => c.toBlob((b) => (b ? resolve(b) : reject(new Error("แปลงภาพไม่ได้"))), "image/jpeg", 0.92));
}

/** Images of the scanned card kept in the browser only, for the confirm dialog. */
export interface CardImages {
  /** The whole captured card (JPEG data URL). */
  card: string;
  /** The portrait area of the card (JPEG data URL). */
  photo: string;
}

/** Cuts the portrait area out of a card crop (see photoRegion). */
function cropPhoto(card: HTMLCanvasElement): string {
  const r = photoRegion(card.width, card.height);
  const c = document.createElement("canvas");
  c.width = Math.round(r.w);
  c.height = Math.round(r.h);
  c.getContext("2d")!.drawImage(card, r.x, r.y, r.w, r.h, 0, 0, c.width, c.height);
  return c.toDataURL("image/jpeg", 0.85);
}

/** Calls onScanned once with what was read; remount (change the key) to scan again. */
export function IdCardScanner({ onScanned }: { onScanned: (scan: IdCardScan, images: CardImages) => void }) {
  const videoRef = useRef<HTMLVideoElement>(null);
  const streamRef = useRef<MediaStream | null>(null);
  const [phase, setPhase] = useState<Phase>("starting");
  const [message, setMessage] = useState("กำลังเปิดกล้อง…");
  const [progress, setProgress] = useState(0);
  const [snapshot, setSnapshot] = useState<string | null>(null);
  const [cameraError, setCameraError] = useState<string | null>(null);
  const busy = useRef(false);
  const phaseRef = useRef<Phase>("starting");

  const setBoth = (p: Phase, msg: string) => {
    phaseRef.current = p;
    setPhase(p);
    setMessage(msg);
  };

  const retryRef = useRef<() => void>(() => {});
  const startCamera = useCallback(async () => {
    const retry = () => setTimeout(() => retryRef.current(), 3000);
    await Promise.resolve(); // state updates below run after the effect, not inside it
    if (!navigator.mediaDevices?.getUserMedia) {
      setCameraError("เบราว์เซอร์นี้เปิดกล้องไม่ได้ ต้องเปิดเว็บผ่าน https หรือ localhost");
      return;
    }
    try {
      const stream = await navigator.mediaDevices.getUserMedia({
        video: { facingMode: "environment", width: { ideal: 1920 }, height: { ideal: 1080 }, frameRate: { ideal: 30 } },
        audio: false,
      });
      streamRef.current?.getTracks().forEach((t) => t.stop());
      streamRef.current = stream;
      const track = stream.getVideoTracks()[0];
      // Continuous focus/exposure where the webcam supports it (spec 2.2).
      const caps = (track.getCapabilities?.() ?? {}) as Record<string, unknown>;
      const advanced = ["focusMode", "exposureMode", "whiteBalanceMode"]
        .filter((k) => Array.isArray(caps[k]) && (caps[k] as string[]).includes("continuous"))
        .map((k) => ({ [k]: "continuous" }));
      if (advanced.length) track.applyConstraints({ advanced } as MediaTrackConstraints).catch(() => {});
      track.addEventListener("ended", () => {
        setCameraError("กล้องหลุด กำลังเชื่อมต่อใหม่…");
        retry();
      });
      const video = videoRef.current!;
      video.srcObject = stream;
      await video.play();
      setCameraError(null);
      setBoth("waiting", "วางบัตรประชาชนด้านหน้าให้อยู่ในกรอบ แล้วถือนิ่ง ๆ");
    } catch (err) {
      const name = err instanceof DOMException ? err.name : "";
      setCameraError(
        name === "NotAllowedError"
          ? "ไม่ได้รับอนุญาตให้ใช้กล้อง กรุณากดอนุญาตกล้องในเบราว์เซอร์ แล้วโหลดหน้านี้ใหม่"
          : "เปิดกล้องไม่ได้ กำลังลองใหม่…",
      );
      if (name !== "NotAllowedError") retry();
    }
  }, []);

  useEffect(() => {
    retryRef.current = () => void startCamera();
    const first = setTimeout(() => retryRef.current(), 0);
    let lock: { release: () => Promise<void> } | null = null;
    const wake = async () => {
      try {
        lock = await (navigator as Navigator & { wakeLock?: { request: (t: "screen") => Promise<typeof lock> } }).wakeLock?.request("screen") ?? null;
      } catch {
        lock = null;
      }
    };
    void wake();
    const onVisible = () => document.visibilityState === "visible" && void wake();
    document.addEventListener("visibilitychange", onVisible);
    return () => {
      clearTimeout(first);
      retryRef.current = () => {};
      document.removeEventListener("visibilitychange", onVisible);
      void lock?.release().catch(() => {});
      streamRef.current?.getTracks().forEach((t) => t.stop());
    };
  }, [startCamera]);

  useEffect(() => {
    const mid = document.createElement("canvas");
    const small = document.createElement("canvas");
    let steady: SteadyState = { prev: null, count: 0 };
    let blocked: Uint8ClampedArray | null = null;
    let lastTry = 0;
    let stopped = false;

    const read = async (video: HTMLVideoElement, rect: Rect, first: Uint8ClampedArray) => {
      busy.current = true;
      blocked = first;
      const started = Date.now();
      try {
        // Burst: grab frames first, encode later (spec 4.1).
        const shots: { canvas: HTMLCanvasElement; sharp: number }[] = [];
        for (let i = 0; i < BURST_COUNT; i++) {
          if (i) await sleep(BURST_GAP_MS);
          const s = sampleGuide(video, rect, mid, small);
          shots.push({ canvas: cropCanvas(video, rect), sharp: sharpness(s, SAMPLE_W, SAMPLE_H) });
        }
        shots.sort((a, b) => b.sharp - a.sharp);
        const usable = shots.filter((s) => s.sharp >= shots[0].sharp * BLUR_RATIO);
        setSnapshot(usable[0].canvas.toDataURL("image/jpeg", 0.8));
        setBoth("reading", "ถ่ายภาพแล้ว เอาบัตรออกได้เลย · กำลังอ่านบัตร…");
        const slow = setTimeout(() => setMessage("ระบบอ่านช้ากว่าปกติ กรุณารอสักครู่"), SLOW_MS);
        try {
          const blobs = await Promise.all(usable.map((s) => toJpeg(s.canvas)));
          const scan = await api.scanIdCard(blobs);
          await sleep(Math.max(0, SNAPSHOT_MIN_MS - (Date.now() - started)));
          stopped = true;
          setBoth("done", "อ่านบัตรแล้ว กรุณาตรวจสอบข้อมูล");
          onScanned(scan, { card: usable[0].canvas.toDataURL("image/jpeg", 0.85), photo: cropPhoto(usable[0].canvas) });
          return;
        } finally {
          clearTimeout(slow);
        }
      } catch (err) {
        setSnapshot(null);
        setBoth("notice", errorMessage(err));
        await sleep(NOTICE_MIN_MS);
        if (phaseRef.current === "notice") setBoth("waiting", "วางบัตรประชาชนด้านหน้าให้อยู่ในกรอบ แล้วถือนิ่ง ๆ");
      } finally {
        lastTry = Date.now();
        steady = { prev: null, count: 0 };
        setProgress(0);
        busy.current = false;
      }
    };

    const timer = setInterval(() => {
      const video = videoRef.current;
      if (stopped || busy.current || !video || video.readyState < 2 || !video.videoWidth || document.hidden) return;
      const rect = guideRect(video.videoWidth, video.videoHeight);
      const sample = sampleGuide(video, rect, mid, small);
      // Do not read the same card again until the picture changes (spec 4 step 6).
      if (blocked) {
        if (maxTileDiff(blocked, sample) < CHANGED_MIN) return;
        blocked = null;
      }
      const next = trackSteady(steady, sample);
      steady = next.state;
      setProgress(next.progress);
      if (phaseRef.current === "waiting" && next.progress > 0) setBoth("holding", "เห็นบัตรแล้ว ถือนิ่ง ๆ อีกนิด…");
      if (phaseRef.current === "holding" && next.progress === 0) setBoth("waiting", "วางบัตรประชาชนด้านหน้าให้อยู่ในกรอบ แล้วถือนิ่ง ๆ");
      if (next.progress >= 1 && Date.now() - lastTry >= RETRY_GAP_MS) void read(video, rect, sample);
    }, POLL_MS);
    return () => {
      stopped = true;
      clearInterval(timer);
    };
  }, [onScanned]);

  const frameColour = phase === "reading" || phase === "done" ? "var(--color-ok, #0f6a31)" : phase === "holding" ? "#f6e547" : "#ffffff";

  return (
    <div style={{ maxWidth: "40rem", margin: "var(--space-lg) auto 0" }}>
      <div
        style={{ position: "relative", aspectRatio: "16 / 9", borderRadius: "var(--radius-lg, 28px)", overflow: "hidden", background: "#111a2d" }}
        data-testid="idcard-camera"
      >
        <video ref={videoRef} playsInline muted style={{ width: "100%", height: "100%", objectFit: "cover" }} aria-label="ภาพจากกล้อง" />
        {snapshot && (
          // eslint-disable-next-line @next/next/no-img-element
          <img src={snapshot} alt="ภาพบัตรที่ถ่ายไว้" style={{ position: "absolute", inset: 0, width: "100%", height: "100%", objectFit: "contain", background: "#111a2d" }} />
        )}
        {!snapshot && (
          <div
            aria-hidden="true"
            style={{
              position: "absolute",
              left: "15%",
              width: "70%",
              top: "50%",
              transform: "translateY(-50%)",
              aspectRatio: "85.6 / 54",
              border: `3px ${phase === "waiting" ? "dashed" : "solid"} ${frameColour}`,
              borderRadius: "14px",
              boxShadow: "0 0 0 9999px rgba(0,0,0,.35)",
              transition: "border-color 150ms",
            }}
          />
        )}
        {cameraError && (
          <div role="alert" style={{ position: "absolute", inset: 0, display: "grid", placeItems: "center", padding: "1.5rem", textAlign: "center", color: "#fafcff", background: "rgba(17,26,45,.85)", fontSize: "1.1rem" }}>
            {cameraError}
          </div>
        )}
      </div>
      <div
        role="progressbar"
        aria-label="ถือบัตรนิ่ง"
        aria-valuemin={0}
        aria-valuemax={100}
        aria-valuenow={Math.round(progress * 100)}
        style={{ height: "8px", borderRadius: "999px", background: "var(--color-rule, #dde1ea)", marginTop: "0.75rem", overflow: "hidden" }}
      >
        <div style={{ height: "100%", width: `${progress * 100}%`, background: "var(--color-blue, #2154d8)", transition: "width 100ms linear" }} />
      </div>
      <p
        role="status"
        aria-live="polite"
        className={phase === "notice" ? "err-box" : undefined}
        style={{ fontSize: "1.2rem", textAlign: "center", marginTop: "0.75rem" }}
        data-testid="idcard-status"
      >
        {message}
      </p>
    </div>
  );
}
