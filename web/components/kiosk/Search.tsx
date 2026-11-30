"use client";

import { useEffect, useRef, useState, type FormEvent } from "react";
import { Badge, Icon } from "@/components/Icons";
import { SERVICES } from "@/components/home/data";
import { api, errorMessage, type HandbookItem } from "@/lib/api";
import { useDictation } from "@/lib/useDictation";
import { useKiosk } from "./KioskContext";

/** Shortest names make the best search words; the mockup names carry extra notes in brackets. */
const POPULAR = SERVICES.slice(0, 10).map(([name, agency, state]) => ({
  name,
  agency,
  state,
  query: name.replace(/\s*\(.*?\)\s*/g, " ").split("/")[0].trim(),
}));

/** Phase 1 search: anyone, no login, at most 5 results (kiosk-steps.md 1.2.3). */
export function Search({ initial }: { initial?: string }) {
  const k = useKiosk();
  const { t } = k;
  const [q, setQ] = useState(initial ?? "");
  const [items, setItems] = useState<HandbookItem[] | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const abortRef = useRef<AbortController | null>(null);
  const inputRef = useRef<HTMLInputElement>(null);

  const dict = useDictation(k.speechLang, {
    onStart: () => k.setPhase("listen"),
    onEnd: () => k.setPhase("idle"),
    onError: () => setError(t.noMic),
  });

  const run = async (raw: string, category = "free") => {
    const query = raw.trim();
    if (!query) return;
    abortRef.current?.abort();
    const ctrl = new AbortController();
    abortRef.current = ctrl;
    setBusy(true);
    setError(null);
    k.setPhase("think");
    k.usage("search", category);
    try {
      const found = await api.searchHandbook(query, 5, ctrl.signal);
      setItems(found);
      k.say(found.length ? t.sayService(found.length) : t.noResults);
    } catch (err) {
      if (ctrl.signal.aborted) return;
      setError(errorMessage(err));
      k.setPhase("idle");
    } finally {
      if (!ctrl.signal.aborted) setBusy(false);
    }
  };

  useEffect(() => {
    // the search starts after mount, like a tap on "search"
    const id = initial ? window.setTimeout(() => void run(initial), 0) : undefined;
    if (!initial) inputRef.current?.focus();
    return () => {
      window.clearTimeout(id);
      abortRef.current?.abort();
    };
    // run once for the query the screen opened with
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  useEffect(() => {
    const list = items?.length ? items.map((i, n) => `${n + 1}. ${i.title}`).join(" ") : "";
    k.setScreenSpeech(items ? `${t.results(items.length)}. ${list}` : `${t.searchTitle}. ${t.searchHint}`);
  }, [items, k, t]);

  const onSubmit = (e: FormEvent) => {
    e.preventDefault();
    k.setInputMode("touch");
    void run(q);
  };

  return (
    <div className="k-screen k-search">
      <h1 className="k-title">{t.searchTitle}</h1>
      {t.contentThaiOnly && <p className="k-note">{t.contentThaiOnly}</p>}
      <form className="k-searchbar" role="search" onSubmit={onSubmit}>
        <label htmlFor="k-q" className="sr">{t.searchHint}</label>
        <input
          ref={inputRef}
          id="k-q"
          type="search"
          value={dict.interim || q}
          onChange={(e) => setQ(e.target.value)}
          placeholder={t.searchHint}
          autoComplete="off"
          enterKeyHint="search"
          data-testid="kiosk-search-input"
        />
        <button
          type="button"
          className="k-icon-btn"
          aria-pressed={dict.listening}
          aria-label={dict.listening ? t.micStop : t.micStart}
          onClick={() => {
            k.stopSpeech();
            k.setInputMode("voice");
            dict.start((heard) => {
              setQ(heard);
              void run(heard);
            });
          }}
          data-testid="kiosk-search-mic"
        >
          <Icon id="i-mic" />
        </button>
        <button type="submit" className="k-btn primary" disabled={busy || !q.trim()} data-testid="kiosk-search-submit">
          {busy ? t.searching : t.searchButton}
        </button>
      </form>
      {error && <p className="k-error" role="alert">{error}</p>}

      {items === null ? (
        <section aria-labelledby="k-popular">
          <h2 id="k-popular" className="k-h2">{t.popular}</h2>
          <ul className="k-chips" role="list">
            {POPULAR.map((p) => (
              <li key={p.name}>
                <button
                  type="button"
                  className="k-chip"
                  onClick={() => {
                    k.setInputMode("touch");
                    setQ(p.query);
                    void run(p.query, p.name);
                  }}
                >
                  <span className="k-chip-name">{p.name}</span>
                  <Badge state={p.state} />
                </button>
              </li>
            ))}
          </ul>
        </section>
      ) : (
        <section aria-live="polite" aria-labelledby="k-results">
          <h2 id="k-results" className="k-h2">{items.length ? t.results(items.length) : t.noResults}</h2>
          <ol className="k-results">
            {items.map((item) => (
              <li key={item.id}>
                <button
                  type="button"
                  className="k-result"
                  onClick={() => {
                    k.usage("view_service", item.category);
                    k.go({ name: "service", item });
                  }}
                  data-testid="kiosk-search-result"
                >
                  <b>{item.title}</b>
                  <small>{item.agency}</small>
                  <span className="k-result-facts">
                    <span>{t.fee}: {item.fee > 0 ? t.baht(item.fee) : t.free}</span>
                    <span>{t.days}: {t.dayCount(item.days)}</span>
                  </span>
                  <span className="k-tile-go" aria-hidden="true"><Icon id="i-arrow" /></span>
                </button>
              </li>
            ))}
          </ol>
          {!items.length && (
            <div className="k-acts">
              <button type="button" className="k-btn" onClick={() => k.go({ name: "talk", question: q })}>{t.askAbout}</button>
            </div>
          )}
        </section>
      )}
    </div>
  );
}
