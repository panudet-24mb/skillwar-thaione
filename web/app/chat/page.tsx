"use client";

import { useSearchParams } from "next/navigation";
import { Suspense, useEffect, useRef, useState, type FormEvent, type KeyboardEvent } from "react";
import { ElephantSvg, Icon } from "@/components/Icons";
import { ChatMessageView } from "@/components/chat/ChatMessageView";
import { useChat } from "@/lib/useChat";

const SUGGESTIONS = [
  "ทำบัตรประชาชนใหม่ต้องใช้อะไรบ้าง",
  "อยากทำหนังสือมอบอำนาจ",
  "ขอยื่นคำร้องทั่วไป",
  "ตอนนี้รถติดไหม",
  "ต่อใบขับขี่ต้องทำยังไง",
];

/** โหมดถามตอบกับน้องช้าง (FR7.3): streaming answer, sources, CCTV card and form drafts. */
function ChatScreen() {
  const params = useSearchParams();
  const { messages, busy, send, reset } = useChat();
  const [text, setText] = useState("");
  const logRef = useRef<HTMLDivElement>(null);
  const inputRef = useRef<HTMLTextAreaElement>(null);
  const sentQ = useRef<string | null>(null);

  // a question from the home page arrives as ?q= and is sent once
  useEffect(() => {
    const q = params.get("q");
    if (q && sentQ.current !== q) {
      sentQ.current = q;
      void send(q);
    }
  }, [params, send]);

  useEffect(() => {
    const el = logRef.current;
    if (el) el.scrollTop = el.scrollHeight;
  }, [messages]);

  const submit = (value: string) => {
    if (!value.trim() || busy) return;
    void send(value);
    setText("");
    inputRef.current?.focus();
  };
  const onSubmit = (e: FormEvent) => {
    e.preventDefault();
    submit(text);
  };
  const onKey = (e: KeyboardEvent<HTMLTextAreaElement>) => {
    if (e.key === "Enter" && !e.shiftKey && !e.nativeEvent.isComposing) {
      e.preventDefault();
      submit(text);
    }
  };

  return (
    <div className="chat-page">
      <div className="chat-top">
        <span className="bp-av" aria-hidden="true"><ElephantSvg /></span>
        <h1 className="bp-title"><b>น้องวัน</b><small>ผู้ช่วย AI ของ ThaiOne · ตอบจากคู่มือสำหรับประชาชน</small></h1>
        <button type="button" className="btn ghost sm" onClick={reset} disabled={busy && !messages.length} data-testid="chat-new-button">
          เริ่มใหม่
        </button>
      </div>

      <div className="log" ref={logRef} role="log" aria-live="polite" aria-label="บทสนทนา" data-testid="chat-log">
        {messages.length === 0 && (
          <div className="bm bot">
            <p>สวัสดีค่ะ น้องวันช่วยตอบเรื่องราชการ ดูสภาพจราจรจากกล้อง CCTV และช่วยกรอกแบบฟอร์มให้ได้ พิมพ์ถามได้เลยค่ะ</p>
          </div>
        )}
        {messages.map((m) => <ChatMessageView key={m.id} message={m} speakable />)}
      </div>

      <div>
        <div className="quick" role="group" aria-label="หัวข้อแนะนำ">
          {SUGGESTIONS.map((s) => (
            <button key={s} type="button" className="qr" onClick={() => submit(s)} disabled={busy} data-testid="chat-suggestion-button">
              {s}
            </button>
          ))}
        </div>
        <form className="composer-row" onSubmit={onSubmit} autoComplete="off" style={{ marginTop: "var(--space-2xs)" }}>
          <label className="sr" htmlFor="chat-input">พิมพ์ข้อความถึงน้องวัน</label>
          <textarea
            id="chat-input"
            ref={inputRef}
            rows={1}
            value={text}
            onChange={(e) => setText(e.target.value)}
            onKeyDown={onKey}
            placeholder="พิมพ์ เช่น ทำบัตรประชาชนใหม่"
            enterKeyHint="send"
            data-testid="chat-input"
          />
          <button type="submit" className="bp-send" aria-label="ส่งข้อความ" disabled={busy || !text.trim()} data-testid="chat-send-button">
            <Icon id="i-up" />
          </button>
        </form>
      </div>
    </div>
  );
}

export default function ChatPage() {
  return (
    <Suspense fallback={<div className="chat-page" />}>
      <ChatScreen />
    </Suspense>
  );
}
