"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { getRecognitionCtor, type Recognition } from "./speech";

export type DictationError = "no-mic" | "denied" | "network";

/**
 * One-shot speech-to-text (S7): start() listens once and calls onFinal with what was heard.
 * Typing stays available everywhere because recognition needs Chrome and a network (S22).
 */
export function useDictation(lang: string, hooks: { onStart?: () => void; onEnd?: () => void; onError?: (e: DictationError) => void } = {}) {
  const recRef = useRef<Recognition | null>(null);
  const hooksRef = useRef(hooks);
  const [listening, setListening] = useState(false);
  const [interim, setInterim] = useState("");
  useEffect(() => {
    hooksRef.current = hooks;
  });
  useEffect(() => () => recRef.current?.abort(), []);

  const stop = useCallback(() => recRef.current?.stop(), []);
  const abort = useCallback(() => {
    recRef.current?.abort();
    recRef.current = null;
    setListening(false);
    setInterim("");
  }, []);

  const start = useCallback((onFinal: (text: string) => void) => {
    const Ctor = getRecognitionCtor();
    if (!Ctor) {
      hooksRef.current.onError?.("no-mic");
      return;
    }
    if (recRef.current) {
      recRef.current.stop();
      return;
    }
    const rec = new Ctor();
    rec.lang = lang;
    rec.interimResults = true;
    rec.maxAlternatives = 1;
    rec.continuous = false;
    let finalText = "";
    rec.onstart = () => {
      setListening(true);
      hooksRef.current.onStart?.();
    };
    rec.onresult = (e) => {
      finalText = Array.from(e.results).map((r) => r[0].transcript).join("");
      setInterim(finalText);
    };
    rec.onerror = (e) => {
      if (e.error === "not-allowed" || e.error === "service-not-allowed") hooksRef.current.onError?.("denied");
      else if (e.error === "network") hooksRef.current.onError?.("network");
    };
    rec.onend = () => {
      recRef.current = null;
      setListening(false);
      setInterim("");
      hooksRef.current.onEnd?.();
      if (finalText.trim()) onFinal(finalText.trim());
    };
    recRef.current = rec;
    try {
      rec.start();
    } catch {
      recRef.current = null;
      setListening(false);
    }
  }, [lang]);

  return { listening, interim, start, stop, abort, supported: () => !!getRecognitionCtor() };
}
