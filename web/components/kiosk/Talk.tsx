"use client";

import { useEffect, useRef, useState, type FormEvent } from "react";
import { Icon } from "@/components/Icons";
import { ChatMessageView } from "@/components/chat/ChatMessageView";
import { PHRASES } from "@/lib/speech";
import { useChat } from "@/lib/useChat";
import { useDictation } from "@/lib/useDictation";
import { useKiosk } from "./KioskContext";

/** Talk to the elephant (the previous /avatar page): voice in, voice out, same chat API as /chat. */
export function Talk({ question }: { question?: string }) {
  const k = useKiosk();
  const { t } = k;
  const [text, setText] = useState("");
  const [notice, setNotice] = useState<string | null>(null);
  const sentInitial = useRef(false);

  const { messages, busy, send } = useChat({
    onStart: () => k.setPhase("think"),
    onReply: (reply) => k.say(reply),
  });

  const fail = (phrase: { text: string; clip: string }) => {
    setNotice(phrase.text);
    k.say(phrase.text, phrase.clip);
  };
  const dict = useDictation(k.speechLang, {
    onStart: () => {
      setNotice(null);
      k.setPhase("listen");
    },
    onEnd: () => k.setPhase("idle"),
    onError: (e) => fail(e === "no-mic" ? PHRASES.noMic : e === "denied" ? PHRASES.micDenied : PHRASES.network),
  });

  useEffect(() => {
    k.usage("talk");
    if (question && !sentInitial.current) {
      sentInitial.current = true;
      void send(question);
    }
    // once per visit to this screen
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const lastUser = [...messages].reverse().find((m) => m.role === "user");
  const lastBot = [...messages].reverse().find((m) => m.role === "bot");

  useEffect(() => {
    k.setScreenSpeech(lastBot?.text || `${t.talkTitle}. ${t.talkSubLong}`);
  }, [lastBot?.text, k, t]);

  const onSubmit = (e: FormEvent) => {
    e.preventDefault();
    if (!text.trim() || busy) return;
    k.stopSpeech();
    k.setInputMode("touch");
    void send(text);
    setText("");
  };

  return (
    <div className="k-screen k-talk">
      <h1 className="k-title">{t.talkTitle}</h1>
      <p className="k-sub">{t.talkSubLong}</p>

      <div className="k-acts">
        <button
          type="button"
          className="k-mic"
          aria-pressed={dict.listening}
          disabled={busy}
          onClick={() => {
            k.stopSpeech();
            k.setInputMode("voice");
            dict.start((heard) => void send(heard));
          }}
          data-testid="avatar-mic-button"
        >
          <Icon id="i-mic" />
          {dict.listening ? t.micStop : t.micStart}
        </button>
        <button type="button" className="k-btn" onClick={() => k.say(PHRASES.greeting.text, PHRASES.greeting.clip)} data-testid="avatar-greet-button">
          <Icon id="i-hand" />{k.lang === "th" ? "ให้น้องวันทักทาย" : "Say hello"}
        </button>
      </div>
      {notice && <p className="k-error" role="alert">{notice}</p>}
      {dict.interim && <p className="k-note" aria-live="polite">{t.heard}: {dict.interim}</p>}

      <div className="panel reply log k-reply" aria-live="polite" aria-label={t.replyHere} data-testid="avatar-reply">
        {!lastBot && <p className="muted">{t.replyHere}</p>}
        {lastUser && <ChatMessageView message={lastUser} />}
        {lastBot && <ChatMessageView message={lastBot} compact />}
      </div>

      <form className="composer-row k-composer" onSubmit={onSubmit} autoComplete="off">
        <label className="sr" htmlFor="avatar-input">{t.typeHere}</label>
        <textarea
          id="avatar-input"
          rows={1}
          value={text}
          onChange={(e) => setText(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === "Enter" && !e.shiftKey && !e.nativeEvent.isComposing) onSubmit(e);
          }}
          placeholder={t.typeHere}
          data-testid="avatar-text-input"
        />
        <button type="submit" className="bp-send" aria-label={t.send} disabled={busy || !text.trim()} data-testid="avatar-send-button">
          <Icon id="i-up" />
        </button>
      </form>
    </div>
  );
}
