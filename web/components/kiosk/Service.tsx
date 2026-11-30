"use client";

import { useEffect, useState } from "react";
import { Icon } from "@/components/Icons";
import type { HandbookItem } from "@/lib/api";
import { appUrl, serviceSpeech } from "@/lib/kiosk";
import { Qr } from "./Qr";
import { useKiosk } from "./KioskContext";

const CRITERIA_PREVIEW = 360;

/** Service card (kiosk-steps.md 1.2.4): fee, time, documents, rules, source and date. */
export function Service({ item }: { item: HandbookItem }) {
  const k = useKiosk();
  const { t, lang } = k;
  const [open, setOpen] = useState(false);
  const criteria = item.criteria.trim();
  const long = criteria.length > CRITERIA_PREVIEW;
  const fee = item.fee > 0 ? t.baht(item.fee) : t.free;
  const qr = appUrl(`/chat?q=${encodeURIComponent(item.title)}`);
  const updated = item.updated_at ? new Date(item.updated_at).toLocaleDateString(lang === "th" ? "th-TH" : "en-GB", { dateStyle: "medium" }) : "";

  useEffect(() => {
    k.setScreenSpeech(serviceSpeech(item, lang));
  }, [item, k, lang]);

  const print = () => {
    k.usage("print", item.category);
    k.print({
      title: item.title,
      lines: [
        [t.agency, item.agency],
        [t.fee, fee],
        [t.days, t.dayCount(item.days)],
        [t.docs, t.docCount(item.doc_count)],
      ],
      next: [t.source],
      qr,
    });
  };

  return (
    <article className="k-screen k-service" aria-labelledby="k-service-title">
      <p className="k-eyebrow">{item.category || item.ministry}</p>
      <h1 id="k-service-title" className="k-title">{item.title}</h1>
      <p className="k-sub">{item.agency}</p>
      {t.contentThaiOnly && <p className="k-note">{t.contentThaiOnly}</p>}

      <dl className="k-facts">
        <div><dt><Icon id="i-receipt" />{t.fee}</dt><dd>{fee}</dd></div>
        <div><dt><Icon id="i-bell" />{t.days}</dt><dd>{t.dayCount(item.days)}</dd></div>
        <div><dt><Icon id="i-book" />{t.docs}</dt><dd>{t.docCount(item.doc_count)}</dd></div>
      </dl>

      {criteria && (
        <section className="k-panel" aria-labelledby="k-criteria">
          <h2 id="k-criteria" className="k-h2">{t.criteria}</h2>
          <p className="k-criteria" id="k-criteria-text">{open || !long ? criteria : `${criteria.slice(0, CRITERIA_PREVIEW)}…`}</p>
          {long && (
            <button type="button" className="k-link" aria-expanded={open} aria-controls="k-criteria-text" onClick={() => setOpen(!open)}>
              {open ? t.showLess : t.showMore}
            </button>
          )}
        </section>
      )}

      <p className="k-source">{t.source}{updated && ` · ${t.updated} ${updated}`}</p>

      <div className="k-service-actions">
        <div className="k-acts">
          <button type="button" className="k-btn primary" onClick={() => k.go({ name: "tasks", service: { title: item.title, handbookId: item.id } })} data-testid="kiosk-service-do">
            <Icon id="i-idcard" />{t.doHere}
          </button>
          <button type="button" className="k-btn" onClick={() => k.go({ name: "talk", question: `${item.title} ต้องทำอย่างไร` })}>
            <Icon id="i-mic" />{t.askAbout}
          </button>
          <button type="button" className="k-btn" onClick={print} data-testid="kiosk-service-print">
            <Icon id="i-receipt" />{t.print}
          </button>
        </div>
        <figure className="k-qr-box">
          <Qr value={qr} label={t.qrTitle} />
          <figcaption>{t.qrTitle}</figcaption>
        </figure>
      </div>
    </article>
  );
}
