"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useRef, useState, type FormEvent, type KeyboardEvent } from "react";
import { Badge, Icon } from "@/components/Icons";
import { CHIPS, LEAD, SERVICES, categoryOf, chatHref, type Service } from "./data";

function Marker() {
  return (
    <>
      <svg className="marker m1" viewBox="-14 -8 148 46" preserveAspectRatio="none" aria-hidden="true" focusable="false">
        <path d="M4 17 C 30 12.5, 72 19.5, 116 13.5" />
      </svg>
      <svg className="marker m2" viewBox="-14 -8 148 46" preserveAspectRatio="none" aria-hidden="true" focusable="false">
        <path d="M110 18.5 C 78 21, 40 16.5, 10 20" />
      </svg>
    </>
  );
}
export { Marker };

function MarqueeCard({ service, hidden }: { service: Service; hidden: boolean }) {
  const [name, agency, state, q] = service;
  const [cc, ci] = categoryOf(name, agency);
  return (
    <Link
      href={chatHref(q)}
      className={`mcard ${cc}`}
      aria-hidden={hidden || undefined}
      tabIndex={hidden ? -1 : undefined}
      data-testid="hero-marquee-card"
    >
      <span className="tile-head">
        <span className="ico"><Icon id={ci} /></span>
        <span className="agency">{agency.split(" · ")[0]}</span>
      </span>
      <b>{name}</b>
      <Badge state={state} />
    </Link>
  );
}

function Track({ list, rev }: { list: Service[]; rev?: boolean }) {
  return (
    <div className={`track${rev ? " rev" : ""}`} aria-hidden={rev || undefined}>
      {list.map((s) => <MarqueeCard key={`a-${s[0]}`} service={s} hidden={!!rev} />)}
      {list.map((s) => <MarqueeCard key={`b-${s[0]}`} service={s} hidden />)}
    </div>
  );
}

/** Loads three.js only when motion is allowed and WebGL2 exists; CSS blobs stay as fallback. */
function HeroRibbons({ heroRef }: { heroRef: React.RefObject<HTMLElement | null> }) {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  useEffect(() => {
    let dispose: (() => void) | undefined;
    let cancelled = false;
    (async () => {
      const { startRibbons, hasWebGL2, prefersReducedMotion } = await import("@/lib/heroRibbons");
      if (prefersReducedMotion() || !hasWebGL2() || !canvasRef.current || !heroRef.current) return;
      const THREE = await import("three");
      if (cancelled || !canvasRef.current || !heroRef.current) return;
      dispose = startRibbons(THREE, canvasRef.current, heroRef.current);
    })().catch((err: unknown) => console.warn("hero ribbons off", err));
    return () => {
      cancelled = true;
      dispose?.();
    };
  }, [heroRef]);
  return <canvas className="gl" ref={canvasRef} aria-hidden="true" />;
}

export function Hero() {
  const router = useRouter();
  const heroRef = useRef<HTMLElement>(null);
  const [who, setWho] = useState<keyof typeof LEAD>("citizen");
  const [q, setQ] = useState("");
  const [error, setError] = useState(false);
  const lead = LEAD[who];

  const ask = (text: string) => {
    const t = text.trim();
    if (!t) {
      setError(true);
      return;
    }
    router.push(chatHref(t));
  };
  const onSubmit = (e: FormEvent) => {
    e.preventDefault();
    ask(q);
  };
  const onKey = (e: KeyboardEvent<HTMLTextAreaElement>) => {
    if (e.key === "Enter" && !e.shiftKey && !e.nativeEvent.isComposing) {
      e.preventDefault();
      ask(q);
    }
  };

  return (
    <section className="hero" id="ask" aria-labelledby="hero-title" ref={heroRef}>
      <div className="blobs" aria-hidden="true"><i /><i /><i /><i /></div>
      <HeroRibbons heroRef={heroRef} />
      <div className="hero-veil" aria-hidden="true" />
      <div className="wrap">
        <h1 id="hero-title">
          <span className="line nw">ทุกเรื่องในไทย</span>
          <br />
          <span className="line nw">
            <span className="mark">จบที่<Marker /></span> ThaiOne
          </span>
        </h1>
        <div className="who-switch enter d1" role="group" aria-label="ฉันเป็น">
          {Object.entries(LEAD).map(([key, v]) => (
            <button
              key={key}
              type="button"
              className={`who${who === key ? " on" : ""}`}
              aria-pressed={who === key}
              onClick={() => setWho(key)}
              data-testid={`hero-audience-${key}`}
            >
              {v.label}
            </button>
          ))}
        </div>
        <p className="lead enter d1" lang={lead.lang} aria-live="polite">{lead.text}</p>

        <div className="composer ring first enter d2">
          <form onSubmit={onSubmit} noValidate>
            <label htmlFor="q">คุณอยากทำเรื่องอะไร</label>
            <textarea
              id="q"
              rows={2}
              aria-describedby="qHint"
              placeholder={lead.placeholder}
              value={q}
              onChange={(e) => { setQ(e.target.value); setError(false); }}
              onKeyDown={onKey}
              data-testid="hero-question-input"
            />
            <div className="bar">
              <div className="extras">
                <Link className="extra" href="/avatar" aria-label="พูดแทนพิมพ์ (คุยกับ avatar)" data-testid="hero-voice-link">
                  <Icon id="i-mic" />
                </Link>
              </div>
              <button type="submit" className="btn send" aria-label="ส่งคำถาม" data-testid="hero-ask-submit">
                <Icon id="i-up" />
              </button>
            </div>
          </form>
        </div>
        <p className={`hint${error ? " err" : ""}`} id="qHint" aria-live="polite">
          {error ? "พิมพ์เรื่องที่อยากถามก่อนกดส่ง" : "ถามทั่วไปฟรี ไม่ต้องเข้าสู่ระบบ · ยื่นเรื่องจริงต้องเข้าสู่ระบบด้วยเบอร์โทร"}
        </p>

        <div className="chips enter d3" aria-label="ตัวอย่างคำถาม">
          {CHIPS.map((c, k) => (
            <Link key={c.label} className="chip" style={{ ["--k" as string]: k }} href={chatHref(c.q)} data-testid="hero-chip">
              <span className={`dot ${c.tone}`}><Icon id={c.icon} /></span>
              {c.label}
            </Link>
          ))}
        </div>

        <div className="marquee" aria-label="บริการที่ถามบ่อย กดเพื่อถาม">
          <Track list={SERVICES.slice(0, 12)} />
          <Track list={SERVICES.slice(11)} rev />
        </div>
      </div>
    </section>
  );
}
