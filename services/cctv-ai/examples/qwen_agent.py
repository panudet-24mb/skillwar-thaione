"""Reference loop: a local Qwen model answering with cctv-ai's cameras and water levels.

Works with any OpenAI-compatible server (Ollama, LM Studio, vLLM, llama.cpp server).
Standard library only, Python 3.10+.

    export LLM_BASE_URL=http://127.0.0.1:11434/v1   # Ollama; LM Studio is :1234/v1, vLLM :8000/v1
    export LLM_MODEL=qwen3.5                        # the model tag on that server; it must accept images
    export LLM_API_KEY=                              # only if the server needs one
    export CCTV_URL=http://127.0.0.1:8090            # cctv-ai serve
    export CCTV_API_KEY=                             # only if cctv-ai was started with one
    python3 qwen_agent.py "แถวพระราม 9 รถติดหรือน้ำท่วมไหม"

The flow:
1. Get tools and the system prompt from GET /v1/tools.
2. Send the question to the model with those tools.
3. For every tool call, POST it to /v1/tools/call. Put the JSON result in a
   "tool" message, and the frames in one "user" message as image_url parts
   (tool messages cannot carry images in the OpenAI format).
4. Repeat until the model answers in text.
"""

from __future__ import annotations

import json
import os
import sys
import urllib.error
import urllib.request

LLM_BASE_URL = os.environ.get("LLM_BASE_URL", "http://127.0.0.1:11434/v1").rstrip("/")
LLM_MODEL = os.environ.get("LLM_MODEL", "qwen3.5")
LLM_API_KEY = os.environ.get("LLM_API_KEY", "")
CCTV_URL = os.environ.get("CCTV_URL", "http://127.0.0.1:8090").rstrip("/")
CCTV_API_KEY = os.environ.get("CCTV_API_KEY", "")
MAX_ROUNDS = 6


def http_json(url: str, body: dict | None = None, key: str = "", timeout: float = 180) -> dict:
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(url, data=data, method="POST" if data else "GET")
    req.add_header("Content-Type", "application/json")
    req.add_header("X-Caller", "qwen-agent")
    if key:
        req.add_header("Authorization", f"Bearer {key}")
    try:
        with urllib.request.urlopen(req, timeout=timeout) as resp:
            return json.load(resp)
    except urllib.error.HTTPError as err:
        detail = err.read().decode(errors="replace")[:500]
        raise RuntimeError(f"{url}: HTTP {err.code}: {detail}") from err


def ask(question: str) -> str:
    spec = http_json(f"{CCTV_URL}/v1/tools", key=CCTV_API_KEY)
    messages: list[dict] = [
        {"role": "system", "content": spec["system_prompt"]},
        {"role": "user", "content": question},
    ]
    for _ in range(MAX_ROUNDS):
        reply = http_json(
            f"{LLM_BASE_URL}/chat/completions",
            {"model": LLM_MODEL, "messages": messages, "tools": spec["tools"], "tool_choice": "auto"},
            key=LLM_API_KEY,
        )
        msg = reply["choices"][0]["message"]
        calls = msg.get("tool_calls") or []
        if not calls:
            return msg.get("content") or ""
        messages.append({"role": "assistant", "content": msg.get("content") or "", "tool_calls": calls})

        image_parts: list[dict] = []
        for call in calls:
            fn = call["function"]
            try:
                result = http_json(
                    f"{CCTV_URL}/v1/tools/call",
                    {"name": fn["name"], "arguments": fn.get("arguments") or "{}"},
                    key=CCTV_API_KEY,
                )
                content = result["content"]
                for img in result["images"]:
                    stale = " (stale: camera failed, last good frame)" if img["stale"] else ""
                    image_parts.append({"type": "text", "text": f"Camera {img['camera_key']}, captured {img['captured_at']}{stale}:"})
                    image_parts.append({"type": "image_url", "image_url": {"url": img["data_url"]}})
            except RuntimeError as err:
                # Tell the model what failed so it can try another camera or say so.
                content = json.dumps({"error": str(err)})
            print(f"[tool] {fn['name']} {fn.get('arguments')}", file=sys.stderr)
            messages.append({"role": "tool", "tool_call_id": call["id"], "content": content})

        if image_parts:
            messages.append({"role": "user", "content": image_parts})
    return "ขออภัย ตอบไม่ได้ในจำนวนรอบที่กำหนด"


if __name__ == "__main__":
    if len(sys.argv) < 2:
        sys.exit('usage: qwen_agent.py "<question>"')
    print(ask(" ".join(sys.argv[1:])))
