"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import {
  api,
  errorMessage,
  getToken,
  type ChatEvent,
  type ChatHistoryItem,
  type ChatSource,
  type CctvCamera,
  type CctvObservation,
  type FloodStation,
  type FormDraft,
  type TraceEvent,
} from "./api";

export interface ChatMessage {
  id: string;
  role: "user" | "bot";
  text: string;
  sources: ChatSource[];
  cctv: CctvObservation[];
  /** cameras the orchestrator looked at, with the live frame and the model's assessment */
  cameras: CctvCamera[];
  flood: FloodStation[];
  /** classify, retrieve, generate steps in arrival order */
  trace: TraceEvent[];
  drafts: FormDraft[];
  error?: string;
  streaming: boolean;
}

const SESSION_KEY = "thaione.chat.session";
/** Longer than a StrictMode remount, shorter than any real navigation away and back. */
const RETURN_MS = 300;
const PENDING_DRAFT_KEY = "thaione.chat.pendingDraft";

let seq = 0;
const newId = () => `m${Date.now().toString(36)}${(seq++).toString(36)}`;

export const botMessage = (text: string, extra: Partial<ChatMessage> = {}): ChatMessage => ({
  id: newId(), role: "bot", text, sources: [], cctv: [], cameras: [], flood: [], trace: [], drafts: [], streaming: false, ...extra,
});

export function applyEvent(m: ChatMessage, e: ChatEvent): ChatMessage {
  switch (e.type) {
    case "token":
      return { ...m, text: m.text + e.text };
    case "trace":
      return { ...m, trace: [...m.trace, e.trace] };
    case "sources":
      return { ...m, sources: e.sources };
    case "cctv":
      return { ...m, cctv: e.observations, cameras: e.cameras };
    case "flood":
      return { ...m, flood: e.stations };
    case "form_draft":
      return { ...m, drafts: [...m.drafts, e.draft] };
    case "error":
      return { ...m, error: e.message };
    default:
      return m;
  }
}

/** A stored turn from GET /chat/history as a message bubble. */
export function historyMessage(h: ChatHistoryItem): ChatMessage {
  return h.role === "user"
    ? { ...botMessage(h.content), role: "user" }
    : botMessage(h.content, { sources: h.sources ?? [] });
}

/** Keeps a draft across the login redirect so the user can still confirm it. */
export function savePendingDraft(draft: FormDraft): void {
  try {
    sessionStorage.setItem(PENDING_DRAFT_KEY, JSON.stringify(draft));
  } catch {
    /* storage full or blocked: the user can ask again after login */
  }
}

function takePendingDraft(): FormDraft | null {
  try {
    const raw = sessionStorage.getItem(PENDING_DRAFT_KEY);
    if (!raw) return null;
    sessionStorage.removeItem(PENDING_DRAFT_KEY);
    return JSON.parse(raw) as FormDraft;
  } catch {
    return null;
  }
}

export interface UseChatOptions {
  /** Called with the full reply text once a stream ends (the avatar speaks it). */
  onReply?: (text: string, message: ChatMessage) => void;
  onStart?: () => void;
}

export function useChat(options: UseChatOptions = {}) {
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [busy, setBusy] = useState(false);
  const sessionRef = useRef<string | null>(null);
  // The open conversation, for the chat history list (the ref is what requests use).
  const [currentSession, setCurrentSession] = useState<string | null>(null);
  const abortRef = useRef<AbortController | null>(null);
  const hiddenAt = useRef<number | null>(null);
  const optsRef = useRef(options);
  useEffect(() => {
    optsRef.current = options;
  });

  // Every visit starts a new conversation; earlier ones are opened from the chat history
  // (open below). The one exception is a draft kept across the login redirect: that visit
  // continues the conversation the draft came from, so the user can confirm it.
  useEffect(() => {
    let cancelled = false;
    // Next.js (Cache Components) keeps this page's state while it is hidden and re-runs this
    // effect when the user comes back, so a return visit must drop the old messages too.
    // React dev StrictMode also re-runs it, but right away; a real return comes later.
    const returning = hiddenAt.current !== null && Date.now() - hiddenAt.current > RETURN_MS;
    if (returning) abortRef.current?.abort();
    const pending = takePendingDraft();
    const sid = pending ? localStorage.getItem(SESSION_KEY) : null;
    if (!pending) localStorage.removeItem(SESSION_KEY);
    sessionRef.current = sid;
    (async () => {
      let restored: ChatMessage[] = [];
      if (sid && getToken()) {
        try {
          const history = await api.chatHistory(sid);
          restored = history.map(historyMessage);
        } catch {
          /* history is optional: start a fresh view */
        }
      }
      if (pending) restored.push(botMessage("นี่คือร่างแบบฟอร์มที่ค้างไว้ ตรวจข้อมูลแล้วกดยืนยันได้เลยค่ะ", { drafts: [pending] }));
      if (cancelled) return;
      setCurrentSession(sid);
      if (returning) {
        setBusy(false);
        setMessages(restored);
      } else if (restored.length) {
        setMessages((cur) => [...restored, ...cur]);
      }
    })();
    return () => {
      // Only stop the history restore here. React dev StrictMode runs this
      // cleanup right after mount, so aborting the in-flight chat stream here
      // killed the first question sent from ?q= and left the reply stuck.
      cancelled = true;
      hiddenAt.current = Date.now();
    };
  }, []);

  const update = (id: string, fn: (m: ChatMessage) => ChatMessage) =>
    setMessages((cur) => cur.map((m) => (m.id === id ? fn(m) : m)));

  const send = useCallback(async (raw: string) => {
    const text = raw.trim();
    if (!text) return;
    abortRef.current?.abort();
    const ctrl = new AbortController();
    abortRef.current = ctrl;
    const user: ChatMessage = { ...botMessage(text), role: "user" };
    const bot = botMessage("", { streaming: true });
    let final: ChatMessage = bot;
    setMessages((cur) => [...cur, user, bot]);
    setBusy(true);
    optsRef.current.onStart?.();
    try {
      await api.chat(text, sessionRef.current, (e) => {
        final = applyEvent(final, e);
        if (e.type === "done" && e.session_id) {
          sessionRef.current = e.session_id;
          setCurrentSession(e.session_id);
          localStorage.setItem(SESSION_KEY, e.session_id);
        }
        update(bot.id, (m) => applyEvent(m, e));
      }, ctrl.signal);
    } catch (err) {
      if (ctrl.signal.aborted) return;
      final = { ...final, error: errorMessage(err) };
      update(bot.id, (m) => ({ ...m, error: errorMessage(err) }));
    } finally {
      if (ctrl.signal.aborted) {
        // superseded by a newer question or a reset: never leave this bubble spinning
        update(bot.id, (m) => ({ ...m, streaming: false }));
      } else {
        update(bot.id, (m) => ({ ...m, streaming: false }));
        setBusy(false);
        optsRef.current.onReply?.(final.error && !final.text ? final.error : final.text, final);
      }
    }
  }, []);

  const reset = useCallback(() => {
    abortRef.current?.abort();
    sessionRef.current = null;
    setCurrentSession(null);
    localStorage.removeItem(SESSION_KEY);
    setMessages([]);
    setBusy(false);
  }, []);

  /** Opens an earlier conversation from the chat history; later questions continue it. */
  const open = useCallback(async (sessionId: string) => {
    abortRef.current?.abort();
    setBusy(false);
    const history = await api.chatHistory(sessionId);
    sessionRef.current = sessionId;
    setCurrentSession(sessionId);
    localStorage.setItem(SESSION_KEY, sessionId);
    setMessages(history.map(historyMessage));
  }, []);

  return { messages, busy, send, reset, open, sessionId: currentSession };
}
