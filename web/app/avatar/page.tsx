"use client";

import dynamic from "next/dynamic";
import { useCallback, useEffect, useRef, useState, type FormEvent } from "react";
import { Icon } from "@/components/Icons";
import { ChatMessageView } from "@/components/chat/ChatMessageView";
import type { Mascot, MascotState } from "@/lib/mascot";
import { PHRASES, canSpeak, createSpeaker, getRecognitionCtor, type Recognition, type Speaker } from "@/lib/speech";
import { useChat } from "@/lib/useChat";

// three.js and WebGL only run in the browser
const Mascot3D = dynamic(() => import("@/components/avatar/Mascot3D"), { ssr: false });

type Phase = "idle" | "listen" | "think" | "talk";
const PHASE_LABEL: Record<Phase, string> = {
  idle: "น้องวันพร้อมคุย",
  listen: "น้องวันกำลังฟัง…",
  think: "น้องวันกำลังคิด…",
  talk: "น้องวันกำลังพูด…",
};

/** โหมดคุยกับ avatar (FR7.4): Thai voice in, Thai voice out, same chat API as /chat. */
export default function AvatarPage() {
  const mascotRef = useRef<Mascot | null>(null);
  const speakerRef = useRef<Speaker | null>(null);
  const recRef = useRef<Recognition | null>(null);
  const voiceOnRef = useRef(true);
  const [phase, setPhase] = useState<Phase>("idle");
  const [voiceOn, setVoiceOn] = useState(true);
  const [listening, setListening] = useState(false);
  const [interim, setInterim] = useState("");
  const [notice, setNotice] = useState<string | null>(null);
  const [text, setText] = useState("");
  const [support, setSupport] = useState({ mic: true, tts: true });

  const toMascot = useCallback((s: MascotState) => mascotRef.current?.setState(s), []);
  const go = useCallback((p: Phase) => {
    setPhase(p);
    toMascot(p);
  }, [toMascot]);

  const say = useCallback((textToSay: string, clip?: string) => {
    if (!voiceOnRef.current || !speakerRef.current) {
      go("idle");
      return;
    }
    speakerRef.current.speak(textToSay, clip);
  }, [go]);

  const { messages, busy, send } = useChat({
    onStart: () => go("think"),
    onReply: (reply) => say(reply),
  });

  useEffect(() => {
    // browser feature detection after mount (not available during server render)
    // eslint-disable-next-line react-hooks/set-state-in-effect
    setSupport({ mic: !!getRecognitionCtor(), tts: canSpeak() });
    speakerRef.current = createSpeaker({ onStart: () => go("talk"), onEnd: () => go("idle") });
    return () => {
      speakerRef.current?.stop();
      recRef.current?.abort();
    };
  }, [go]);

  const onMascotReady = useCallback((m: Mascot | null) => {
    mascotRef.current = m;
  }, []);

  const toggleVoice = () => {
    const next = !voiceOn;
    voiceOnRef.current = next;
    setVoiceOn(next);
    if (!next) {
      speakerRef.current?.stop();
      go("idle");
    }
  };

  const fail = (phrase: { text: string; clip: string }) => {
    setNotice(phrase.text);
    say(phrase.text, phrase.clip);
  };

  const toggleMic = () => {
    const Ctor = getRecognitionCtor();
    if (!Ctor) {
      fail(PHRASES.noMic);
      return;
    }
    if (recRef.current) {
      recRef.current.stop();
      return;
    }
    speakerRef.current?.stop();
    const rec = new Ctor();
    rec.lang = "th-TH";
    rec.interimResults = true;
    rec.maxAlternatives = 1;
    rec.continuous = false;
    let finalText = "";
    rec.onstart = () => {
      setListening(true);
      setNotice(null);
      go("listen");
    };
    rec.onresult = (e) => {
      finalText = Array.from(e.results).map((r) => r[0].transcript).join("");
      setInterim(finalText);
    };
    rec.onerror = (e) => {
      if (e.error === "not-allowed" || e.error === "service-not-allowed") fail(PHRASES.micDenied);
      else if (e.error === "network") fail(PHRASES.network);
    };
    rec.onend = () => {
      recRef.current = null;
      setListening(false);
      setInterim("");
      if (finalText.trim()) void send(finalText);
      else go("idle");
    };
    recRef.current = rec;
    try {
      rec.start();
    } catch {
      recRef.current = null;
      setListening(false);
    }
  };

  const onSubmit = (e: FormEvent) => {
    e.preventDefault();
    if (!text.trim() || busy) return;
    speakerRef.current?.stop();
    void send(text);
    setText("");
  };

  const lastUser = [...messages].reverse().find((m) => m.role === "user");
  const lastBot = [...messages].reverse().find((m) => m.role === "bot");

  return (
    <div className="wrap">
      <div className="avatar-page">
        <div onPointerEnter={() => toMascot("hover-on")} onPointerLeave={() => toMascot("hover-off")}>
          <Mascot3D onReady={onMascotReady} label={PHASE_LABEL[phase]} />
        </div>

        <div className="talk-panel">
          <div>
            <h1 className="h2">คุยกับน้องวัน</h1>
            <p className="sub">กดปุ่มไมค์แล้วพูดภาษาไทย น้องวันจะตอบเป็นเสียง ใช้ผู้ช่วยตัวเดียวกับโหมดถามตอบ</p>
          </div>

          <div className="acts" style={{ marginTop: 0 }}>
            <button
              type="button"
              className="mic-big"
              aria-pressed={listening}
              onClick={toggleMic}
              disabled={busy}
              data-testid="avatar-mic-button"
            >
              <Icon id="i-mic" />
              {listening ? "หยุดฟัง" : "กดแล้วพูด"}
            </button>
            <button
              type="button"
              className="bp-icon"
              aria-pressed={voiceOn}
              onClick={toggleVoice}
              aria-label={voiceOn ? "ปิดเสียงตอบ" : "เปิดเสียงตอบ"}
              title={voiceOn ? "ปิดเสียงตอบ" : "เปิดเสียงตอบ"}
              data-testid="avatar-voice-toggle"
            >
              <Icon id="i-speaker" />
            </button>
            <button
              type="button"
              className="btn ghost sm"
              onClick={() => say(PHRASES.greeting.text, PHRASES.greeting.clip)}
              data-testid="avatar-greet-button"
            >
              ให้น้องวันทักทาย
            </button>
          </div>
          {!support.mic && <p className="muted">เบราว์เซอร์นี้ฟังเสียงไม่ได้ พิมพ์ข้อความด้านล่างแทนได้ (ใช้ Google Chrome เพื่อพูด)</p>}
          {!support.tts && <p className="muted">เบราว์เซอร์นี้อ่านออกเสียงไม่ได้ คำตอบจะแสดงเป็นข้อความ</p>}
          {notice && <p className="err-box" role="alert">{notice}</p>}
          {interim && <p className="muted" aria-live="polite">ได้ยินว่า: {interim}</p>}

          <div className="panel reply log" aria-live="polite" aria-label="คำตอบล่าสุด" data-testid="avatar-reply">
            {!lastBot && <p className="muted">คำตอบของน้องวันจะแสดงที่นี่ด้วย</p>}
            {lastUser && <ChatMessageView message={lastUser} />}
            {lastBot && <ChatMessageView message={lastBot} compact />}
          </div>

          <form className="composer-row" onSubmit={onSubmit} autoComplete="off">
            <label className="sr" htmlFor="avatar-input">พิมพ์ข้อความแทนการพูด</label>
            <textarea
              id="avatar-input"
              rows={1}
              value={text}
              onChange={(e) => setText(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === "Enter" && !e.shiftKey && !e.nativeEvent.isComposing) onSubmit(e);
              }}
              placeholder="หรือพิมพ์ถามตรงนี้"
              data-testid="avatar-text-input"
            />
            <button type="submit" className="bp-send" aria-label="ส่งข้อความ" disabled={busy || !text.trim()} data-testid="avatar-send-button">
              <Icon id="i-up" />
            </button>
          </form>
        </div>
      </div>
    </div>
  );
}
