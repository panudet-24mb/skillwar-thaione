"use client";

import dynamic from "next/dynamic";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Icon } from "@/components/Icons";
import { KioskContext, type KioskApi, type Phase, type Screen, type SlipData } from "@/components/kiosk/KioskContext";
import { HelpDialog, IdleDialog, PrintSlip } from "@/components/kiosk/Overlays";
import { Home } from "@/components/kiosk/Home";
import { Search } from "@/components/kiosk/Search";
import { Service } from "@/components/kiosk/Service";
import { Talk } from "@/components/kiosk/Talk";
import { Tasks } from "@/components/kiosk/Tasks";
import { api, clearSession, type InputMode, type UsageEvent } from "@/lib/api";
import {
  IDLE_ANSWER_S, IDLE_ASK_MS, KIOSK_CODE, KIOSK_KIND, SPEECH_LANG, TEXT, takePendingTask, type Lang, type TextSize,
} from "@/lib/kiosk";
import type { Mascot, MascotState } from "@/lib/mascot";
import { canSpeak, createSpeaker, type Speaker } from "@/lib/speech";
import { useSession } from "@/lib/useSession";

// three.js and WebGL only run in the browser
const Mascot3D = dynamic(() => import("@/components/avatar/Mascot3D"), { ssr: false });

const CHAT_SESSION_KEY = "thaione.chat.session";

/**
 * ThaiOne kiosk on /avatar (research/kiosk/kiosk-steps.md Phase 1-2), with the elephant "น้องวัน".
 * Built for a portrait kiosk screen first; also works on tablets, laptops and phones.
 */
export default function KioskPage() {
  const { user } = useSession();
  const [lang, setLang] = useState<Lang>("th");
  const [size, setSize] = useState<TextSize>(0);
  const [contrast, setContrast] = useState(false);
  const [voiceOn, setVoiceOn] = useState(true);
  const [phase, setPhaseState] = useState<Phase>("idle");
  const [caption, setCaption] = useState<string>(TEXT.th.greetHome);
  const [stack, setStack] = useState<Screen[]>([{ name: "home" }]);
  const [slip, setSlip] = useState<SlipData | null>(null);
  const [help, setHelp] = useState(false);
  const [idleLeft, setIdleLeft] = useState<number | null>(null);
  const [speaking, setSpeaking] = useState(false);
  const [ttsOk, setTtsOk] = useState(true);

  const t = TEXT[lang];
  const speechLang = SPEECH_LANG[lang];
  const screen = stack[stack.length - 1];

  const mascotRef = useRef<Mascot | null>(null);
  const speakerRef = useRef<Speaker | null>(null);
  const voiceRef = useRef(voiceOn);
  const langRef = useRef(speechLang);
  const inputModeRef = useRef<InputMode>("touch");
  const journeyRef = useRef<number | null>(null);
  const journeyOpenRef = useRef(false);
  const screenSpeechRef = useRef("");
  const lastActivity = useRef(0);
  const idleRef = useRef<number | null>(null);
  useEffect(() => {
    voiceRef.current = voiceOn;
    langRef.current = speechLang;
    idleRef.current = idleLeft;
  });

  const mascot = useCallback((s: MascotState) => mascotRef.current?.setState(s), []);
  const setPhase = useCallback((p: Phase) => {
    setPhaseState(p);
    mascot(p);
  }, [mascot]);

  const usage = useCallback((event: UsageEvent, category = "") => {
    api.kioskUsage(KIOSK_CODE, event, category).catch(() => {});
  }, []);

  // speaker, kiosk flags on <html> (hide the site header, scale text), first visit count
  useEffect(() => {
    // browser-only feature check after mount
    // eslint-disable-next-line react-hooks/set-state-in-effect
    setTtsOk(canSpeak());
    speakerRef.current = createSpeaker({
      onStart: () => { setSpeaking(true); setPhase("talk"); },
      onEnd: () => { setSpeaking(false); setPhase("idle"); },
    });
    const html = document.documentElement;
    html.dataset.kiosk = KIOSK_KIND;
    lastActivity.current = Date.now();
    usage("visit");
    return () => {
      speakerRef.current?.stop();
      delete html.dataset.kiosk;
      delete html.dataset.kSize;
      delete html.dataset.kContrast;
    };
  }, [setPhase, usage]);

  useEffect(() => {
    const html = document.documentElement;
    html.dataset.kSize = String(size);
    if (contrast) html.dataset.kContrast = "high";
    else delete html.dataset.kContrast;
    html.lang = lang;
  }, [size, contrast, lang]);

  // a service picked before the login redirect opens again after it
  useEffect(() => {
    if (!user) return;
    const pending = takePendingTask();
    // restoring navigation from sessionStorage after the login redirect
    // eslint-disable-next-line react-hooks/set-state-in-effect
    if (pending) setStack([{ name: "home" }, { name: "tasks", service: pending.service }]);
  }, [user]);

  const say = useCallback((text: string, clip?: string) => {
    setCaption(text);
    if (!voiceRef.current || !speakerRef.current) {
      setPhase("idle");
      return;
    }
    speakerRef.current.speak(text, langRef.current.startsWith("th") ? clip : undefined, langRef.current);
  }, [setPhase]);

  const readAloud = useCallback((text: string) => {
    setCaption(text);
    speakerRef.current?.speak(text, undefined, langRef.current);
    if (journeyRef.current) api.journeyEvent(journeyRef.current, { kiosk: KIOSK_CODE }, "read_aloud").catch(() => {});
  }, []);

  const stopSpeech = useCallback(() => {
    speakerRef.current?.stop();
    setSpeaking(false);
  }, []);

  const go = useCallback((s: Screen) => {
    speakerRef.current?.stop();
    setStack((cur) => [...cur, s]);
  }, []);
  const back = useCallback(() => {
    speakerRef.current?.stop();
    setStack((cur) => (cur.length > 1 ? cur.slice(0, -1) : cur));
  }, []);
  const goHome = useCallback(() => {
    speakerRef.current?.stop();
    setStack([{ name: "home" }]);
    setCaption(TEXT[lang].greetHome);
  }, [lang]);

  const print = useCallback((s: SlipData) => {
    setSlip(s);
    window.setTimeout(() => window.print(), 60);
  }, []);

  /** Clears everything for the next person (S5, kiosk-steps.md 1.2.7): pause the open journey, sign out, reset settings. */
  const endSession = useCallback(() => {
    // the request takes the token when it is sent, so signing out right after is safe
    if (journeyRef.current && journeyOpenRef.current) {
      api.updateJourney(journeyRef.current, { kiosk: KIOSK_CODE }, { status: "paused" }).catch(() => {});
    }
    clearSession();
    try {
      localStorage.removeItem(CHAT_SESSION_KEY);
      sessionStorage.clear();
    } catch {
      /* storage blocked: nothing to clear */
    }
    speakerRef.current?.stop();
    journeyRef.current = null;
    journeyOpenRef.current = false;
    setIdleLeft(null);
    setHelp(false);
    setSlip(null);
    setSize(0);
    setContrast(false);
    setVoiceOn(true);
    setLang("th");
    setStack([{ name: "home" }]);
    setCaption(TEXT.th.greetHome);
    setPhase("idle");
    mascot("wave");
    usage("reset");
    window.scrollTo(0, 0);
  }, [mascot, setPhase, usage]);

  // idle timer: any touch, key or typing counts as activity
  useEffect(() => {
    const touch = () => {
      lastActivity.current = Date.now();
      if (idleRef.current !== null) setIdleLeft(null);
    };
    const events = ["pointerdown", "keydown", "input", "wheel"] as const;
    events.forEach((e) => window.addEventListener(e, touch, { passive: true }));
    const timer = window.setInterval(() => {
      // Next keeps this page alive in the background after the user leaves /avatar.
      // Only the visible kiosk may time out; otherwise it signed the user out of
      // /profile and other pages about 80 s after they logged in there.
      if (!window.location.pathname.startsWith("/avatar") || document.hidden) {
        lastActivity.current = Date.now();
        return;
      }
      const busy = stack.length > 1 || !!user;
      if (!busy) return;
      const idleFor = Date.now() - lastActivity.current;
      if (idleFor < IDLE_ASK_MS) return;
      const left = IDLE_ANSWER_S - Math.floor((idleFor - IDLE_ASK_MS) / 1000);
      if (left <= 0) endSession();
      else setIdleLeft(left);
    }, 1000);
    return () => {
      events.forEach((e) => window.removeEventListener(e, touch));
      window.clearInterval(timer);
    };
  }, [stack.length, user, endSession]);

  const callHelp = () => {
    setHelp(true);
    usage("help");
    if (journeyRef.current) api.journeyEvent(journeyRef.current, { kiosk: KIOSK_CODE }, "help_requested").catch(() => {});
    say(KIOSK_KIND === "main" ? t.helpBodyMain : t.helpBodySecondary);
  };

  const logEvent = (event: "language_changed" | "text_size_changed") => {
    if (journeyRef.current) api.journeyEvent(journeyRef.current, { kiosk: KIOSK_CODE }, event).catch(() => {});
  };

  const ctx = useMemo<KioskApi>(() => ({
    lang, t, speechLang, say, readAloud, stopSpeech, setPhase, mascot, go, back, usage,
    meta: () => ({ kiosk: KIOSK_CODE, input_mode: inputModeRef.current }),
    setInputMode: (m) => { inputModeRef.current = m; },
    setJourneyId: (id, open = false) => { journeyRef.current = id; journeyOpenRef.current = open; },
    setScreenSpeech: (text) => { screenSpeechRef.current = text; },
    print, endSession,
  }), [lang, t, speechLang, say, readAloud, stopSpeech, setPhase, mascot, go, back, usage, print, endSession]);

  const label = { idle: t.stateIdle, listen: t.stateListen, think: t.stateThink, talk: t.stateTalk }[phase];

  return (
    <KioskContext.Provider value={ctx}>
      <div className="kiosk" data-screen={screen.name}>
        <header className="k-top">
          <div className="k-brand">
            <span className="logo-mark" aria-hidden="true" />
            <b>{t.appName}</b>
            <small>{KIOSK_CODE}</small>
          </div>
          <div className="k-tools" role="group" aria-label={lang === "th" ? "ตั้งค่าการแสดงผล" : "Display settings"}>
            <button
              type="button"
              className="k-tool"
              lang={lang === "th" ? "en" : "th"}
              onClick={() => { setLang(lang === "th" ? "en" : "th"); logEvent("language_changed"); }}
              data-testid="kiosk-lang"
            >
              <Icon id="i-globe" />{t.language}
            </button>
            <button
              type="button"
              className="k-tool"
              onClick={() => { setSize(((size + 1) % 3) as TextSize); logEvent("text_size_changed"); }}
              aria-label={`${t.textSize}: ${t.sizes[size]}`}
              data-testid="kiosk-size"
            >
              <span aria-hidden="true" className="k-aa">ก<b>ก</b></span><span className="k-tool-lbl">{t.sizes[size]}</span>
            </button>
            <button type="button" className="k-tool" aria-pressed={contrast} aria-label={t.contrast} onClick={() => setContrast(!contrast)} data-testid="kiosk-contrast">
              <Icon id="i-bulb" /><span className="k-tool-lbl">{t.contrast}</span>
            </button>
            <button
              type="button"
              className="k-tool"
              aria-pressed={voiceOn}
              onClick={() => { if (voiceOn) stopSpeech(); setVoiceOn(!voiceOn); }}
              aria-label={voiceOn ? t.voiceToggleOff : t.voiceToggleOn}
              data-testid="avatar-voice-toggle"
            >
              <Icon id="i-speaker" /><span className="k-tool-lbl">{voiceOn ? t.voiceOn : t.voiceOff}</span>
            </button>
            {user && (
              <button type="button" className="k-tool" aria-label={t.logout} onClick={endSession} data-testid="kiosk-logout">
                <Icon id="i-lock" /><span className="k-tool-lbl">{t.logout}</span>
              </button>
            )}
          </div>
        </header>

        <aside className="k-buddy" aria-label="น้องวัน">
          <div onPointerEnter={() => mascot("hover-on")} onPointerLeave={() => mascot("hover-off")}>
            <Mascot3D onReady={(m) => { mascotRef.current = m; }} label={label} />
          </div>
          <p className="k-bubble" aria-live="polite" data-testid="kiosk-caption">{caption}</p>
        </aside>

        <main className="k-main" id="kiosk-main">
          {screen.name === "home" && <Home />}
          {screen.name === "search" && <Search key={`s-${stack.length}`} initial={screen.q} />}
          {screen.name === "service" && <Service item={screen.item} />}
          {screen.name === "talk" && <Talk question={screen.question} />}
          {screen.name === "tasks" && <Tasks key={user ? "in" : "out"} service={screen.service} />}
        </main>

        <nav className="k-bar" aria-label={t.home}>
          <button type="button" className="k-bar-btn" onClick={back} disabled={stack.length < 2} data-testid="kiosk-back">
            <Icon id="i-arrow" className="i flip" />{t.back}
          </button>
          <button type="button" className="k-bar-btn" onClick={goHome} disabled={screen.name === "home"} data-testid="kiosk-home">
            <Icon id="i-home" />{t.home}
          </button>
          <button
            type="button"
            className="k-bar-btn"
            aria-pressed={speaking}
            disabled={!ttsOk}
            onClick={() => (speaking ? stopSpeech() : readAloud(screenSpeechRef.current || caption))}
            data-testid="kiosk-read"
          >
            <Icon id="i-speaker" />{speaking ? t.stopReading : t.readAloud}
          </button>
          <button type="button" className="k-bar-btn help" onClick={callHelp} data-testid="kiosk-help">
            <Icon id="i-hand" />{t.help}
          </button>
        </nav>
        <p className="k-demo">{t.demo}</p>
      </div>

      {help && <HelpDialog onClose={() => setHelp(false)} />}
      {idleLeft !== null && (
        <IdleDialog
          seconds={idleLeft}
          onStay={() => { lastActivity.current = Date.now(); setIdleLeft(null); }}
          onEnd={endSession}
        />
      )}
      <PrintSlip slip={slip} />
    </KioskContext.Provider>
  );
}
