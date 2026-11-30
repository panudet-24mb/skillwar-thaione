"use client";

import { useEffect, useRef } from "react";
import { Icon } from "@/components/Icons";
import { KIOSK_CODE, KIOSK_KIND } from "@/lib/kiosk";
import { Qr } from "./Qr";
import { useKiosk, type SlipData } from "./KioskContext";

/** Modal dialog that keeps focus inside and closes with Escape. */
function Dialog({ labelId, onClose, children }: { labelId: string; onClose: () => void; children: React.ReactNode }) {
  const ref = useRef<HTMLDialogElement>(null);
  useEffect(() => {
    const d = ref.current;
    if (d && !d.open) d.showModal();
    return () => d?.close();
  }, []);
  return (
    <dialog
      ref={ref}
      className="k-dialog"
      aria-labelledby={labelId}
      onCancel={(e) => {
        e.preventDefault();
        onClose();
      }}
    >
      {children}
    </dialog>
  );
}

/** Asks before the idle reset (S5): 20 s to answer with one tap. */
export function IdleDialog({ seconds, onStay, onEnd }: { seconds: number; onStay: () => void; onEnd: () => void }) {
  const { t } = useKiosk();
  return (
    <Dialog labelId="k-idle-title" onClose={onStay}>
      <h2 id="k-idle-title">{t.idleTitle}</h2>
      <p aria-live="assertive">{t.idleBody(seconds)}</p>
      <div className="k-dialog-acts">
        <button type="button" className="k-btn primary" onClick={onStay} autoFocus data-testid="kiosk-idle-stay">
          {t.idleStay}
        </button>
        <button type="button" className="k-btn" onClick={onEnd} data-testid="kiosk-idle-end">
          {t.idleEnd}
        </button>
      </div>
    </Dialog>
  );
}

/** Help request (H15): the main kiosk calls its volunteer, the secondary one opens a call. */
export function HelpDialog({ onClose }: { onClose: () => void }) {
  const { t } = useKiosk();
  const main = KIOSK_KIND === "main";
  return (
    <Dialog labelId="k-help-title" onClose={onClose}>
      <span className="k-dialog-icon" aria-hidden="true"><Icon id={main ? "i-hand" : "i-cam"} /></span>
      <h2 id="k-help-title">{main ? t.helpTitleMain : t.helpTitleSecondary}</h2>
      <p role="status">{main ? t.helpBodyMain : t.helpBodySecondary}</p>
      <div className="k-dialog-acts">
        <button type="button" className="k-btn primary" onClick={onClose} autoFocus data-testid="kiosk-help-close">
          {t.close}
        </button>
      </div>
    </Dialog>
  );
}

/** Paper summary (H10, V7). Hidden on screen, the only thing shown when printing. */
export function PrintSlip({ slip }: { slip: SlipData | null }) {
  const { t, lang } = useKiosk();
  if (!slip) return null;
  return (
    <section className="k-slip" aria-hidden="true">
      <header>
        <b>ThaiOne</b>
        <span>{t.slipKiosk} {KIOSK_CODE} · {t.slipDate} {new Date().toLocaleString(lang === "th" ? "th-TH" : "en-GB")}</span>
      </header>
      <h1>{slip.title}</h1>
      {slip.ref && <p className="k-slip-ref">{t.ref}: <b>{slip.ref}</b></p>}
      <dl>
        {slip.lines.map(([k, v]) => (
          <div key={k}>
            <dt>{k}</dt>
            <dd>{v}</dd>
          </div>
        ))}
      </dl>
      {slip.next && slip.next.length > 0 && (
        <>
          <h2>{t.slipNext}</h2>
          <ol>{slip.next.map((n) => <li key={n}>{n}</li>)}</ol>
        </>
      )}
      {slip.qr && <Qr value={slip.qr} label={t.qrTitle} size={120} />}
      <footer>{t.slipNote} · {t.demo}</footer>
    </section>
  );
}
