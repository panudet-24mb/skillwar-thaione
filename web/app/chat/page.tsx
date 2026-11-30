"use client";

import { useSearchParams } from "next/navigation";
import { Suspense, useEffect, useRef, useState, type FormEvent, type KeyboardEvent } from "react";
import { ElephantSvg, Icon } from "@/components/Icons";
import { ChatHistoryPanel } from "@/components/chat/ChatHistoryPanel";
import { ChatMessageView } from "@/components/chat/ChatMessageView";
import { errorMessage, type ChatSession } from "@/lib/api";
import { useChat } from "@/lib/useChat";
import { useSession } from "@/lib/useSession";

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
  const { user } = useSession();
  const { messages, busy, send, reset, open, sessionId } = useChat();
  // Title of an earlier conversation opened from the history, shown while continuing it.
  const [resumed, setResumed] = useState<string | null>(null);
  const [text, setText] = useState("");
  // Follow new text only while the reader is at the bottom. Jumping to the bottom on every
  // streamed token pulled the log down while the user scrolled up to read older messages.
  const stick = useRef(true);
  const [showHistory, setShowHistory] = useState(false);
  const [historyError, setHistoryError] = useState<string | null>(null);
  // Refresh the history list after each finished reply.
  const doneCount = messages.filter((m) => m.role === "bot" && !m.streaming).length;
  const openSession = async (s: ChatSession) => {
    setHistoryError(null);
    try {
      await open(s.session_id);
      stick.current = true;
      setResumed(s.title || "บทสนทนาเดิม");
      setShowHistory(false);
      inputRef.current?.focus();
    } catch (err) {
      setHistoryError(errorMessage(err));
    }
  };
  const startNew = () => {
    reset();
    setResumed(null);
  };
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

  const onLogScroll = () => {
    const el = logRef.current;
    if (el) stick.current = el.scrollHeight - el.scrollTop - el.clientHeight < 80;
  };
  useEffect(() => {
    const el = logRef.current;
    if (el && stick.current) el.scrollTop = el.scrollHeight;
  }, [messages]);

  const submit = (value: string) => {
    if (!value.trim() || busy) return;
    stick.current = true; // the user's own new question always scrolls into view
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
      <div className="chat-top" style={{ position: "relative" }}>
        <span className="bp-av" aria-hidden="true"><ElephantSvg /></span>
        <h1 className="bp-title"><b>น้องวัน</b><small>ผู้ช่วย AI ของ ThaiOne · ตอบจากคู่มือสำหรับประชาชน</small></h1>
        <button
          type="button"
          className="btn ghost sm"
          onClick={() => setShowHistory((v) => !v)}
          aria-expanded={showHistory}
          aria-controls="chat-history"
          data-testid="chat-history-button"
        >
          ประวัติแชท
        </button>
        <button type="button" className="btn ghost sm" onClick={startNew} disabled={busy && !messages.length} data-testid="chat-new-button">
          เริ่มใหม่
        </button>
        {/* Floats over the log so the page grid (top, log, composer) keeps its three rows. */}
        {showHistory && (
          <div id="chat-history" style={{ position: "absolute", top: "calc(100% + 0.5rem)", right: 0, width: "min(28rem, 100%)", zIndex: 20 }}>
            {historyError && <p className="err-box" role="alert">{historyError}</p>}
            <ChatHistoryPanel
              currentId={sessionId}
              onOpen={(s) => void openSession(s)}
              onClose={() => setShowHistory(false)}
              refreshKey={String(doneCount)}
            />
          </div>
        )}
      </div>

      <div className="log" ref={logRef} onScroll={onLogScroll} role="log" aria-live="polite" aria-label="บทสนทนา" data-testid="chat-log">
        {messages.length === 0 && (
          <div className="bm bot">
            <p>สวัสดีค่ะ น้องวันช่วยตอบเรื่องราชการ ดูสภาพจราจรจากกล้อง CCTV และช่วยกรอกแบบฟอร์มให้ได้ พิมพ์ถามได้เลยค่ะ</p>
            {user && (
              <p style={{ marginBottom: 0 }}>
                อยากคุยต่อเรื่องเดิม?{" "}
                <button type="button" className="btn ghost sm" onClick={() => setShowHistory(true)} data-testid="chat-open-history">
                  ดูแชทเก่า
                </button>
              </p>
            )}
          </div>
        )}
        {messages.map((m) => <ChatMessageView key={m.id} message={m} speakable />)}
      </div>

      <div>
        {resumed && sessionId && (
          <p className="muted" role="status" style={{ margin: "0 0 var(--space-2xs)", fontSize: "var(--text-sm)", overflow: "hidden", textOverflow: "ellipsis", whiteSpace: "nowrap" }} data-testid="chat-resumed-note">
            กำลังคุยต่อในบทสนทนา &ldquo;{resumed}&rdquo; ·{" "}
            <button type="button" className="linkish" onClick={startNew} style={{ background: "none", border: 0, padding: 0, color: "var(--color-blue)", textDecoration: "underline", cursor: "pointer", font: "inherit" }}>
              เริ่มบทสนทนาใหม่
            </button>
          </p>
        )}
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
