"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { Icon } from "@/components/Icons";
import { ALERTS_REFRESH_EVENT, AUTH_EVENT, api, apiAssetUrl, getToken, type Alert } from "@/lib/api";
import {
  ALERT_POLL_MS,
  alertKey,
  isUnread,
  pickNewAlerts,
  relativeTimeTh,
  sortAlerts,
  unreadCount,
} from "@/lib/alerts";

const SEEN_KEY = "thaione.alerts.seen";
const READ_KEY = "thaione.alerts.read";
const TOAST_MS = 8000;
const MAX_TOASTS = 3;
const MAX_STORED = 300;

const LEVEL_TH: Record<string, string> = {
  high: "หนาแน่น", severe: "ติดขัดมาก", warning: "เฝ้าระวัง", critical: "วิกฤต", medium: "ปานกลาง", low: "คล่องตัว",
};

function loadSet(storage: "local" | "session", key: string): Set<string> {
  try {
    const s = storage === "local" ? window.localStorage : window.sessionStorage;
    const raw = s.getItem(key);
    return new Set(raw ? (JSON.parse(raw) as string[]) : []);
  } catch {
    return new Set();
  }
}

function saveSet(storage: "local" | "session", key: string, set: Set<string>): void {
  try {
    const s = storage === "local" ? window.localStorage : window.sessionStorage;
    s.setItem(key, JSON.stringify([...set].slice(-MAX_STORED)));
  } catch {
    /* storage blocked: the bell still works for this page view */
  }
}

function AlertThumb({ alert }: { alert: Alert }) {
  const [failed, setFailed] = useState(false);
  const src = alert.frame_url ? apiAssetUrl(alert.frame_url, alert.observed_at ?? alert.created_at) : "";
  if (!src || failed) {
    return (
      <span className={`al-thumb none ${alert.kind}`} aria-hidden="true">
        <Icon id={alert.kind === "flood" ? "i-globe" : "i-cam"} />
      </span>
    );
  }
  return (
    // eslint-disable-next-line @next/next/no-img-element -- frames come from the API host, not a fixed remotePattern
    <img className="al-thumb" src={src} alt="" width={72} height={48} loading="lazy" decoding="async" onError={() => setFailed(true)} />
  );
}

function AlertText({ alert, now }: { alert: Alert; now: number }) {
  return (
    <span className="al-text">
      <b>{alert.message || alert.place}</b>
      <small>
        {alert.place}
        {alert.level && <> · {LEVEL_TH[alert.level] ?? alert.level}</>}
        {" · "}
        <time dateTime={alert.created_at} title={new Date(alert.created_at).toLocaleString("th-TH")}>
          {relativeTimeTh(alert.created_at, now)}
        </time>
      </small>
    </span>
  );
}

/**
 * Header bell: polls GET /alerts every 30 s, shows the unread count and a
 * dropdown of recent alerts, and raises a toast for each alert that arrives.
 */
export function AlertsBell() {
  const [items, setItems] = useState<Alert[]>([]);
  const [readLocal, setReadLocal] = useState<Set<string>>(() => new Set());
  const [toasts, setToasts] = useState<Alert[]>([]);
  const [open, setOpen] = useState(false);
  const [loadError, setLoadError] = useState("");
  const [now, setNow] = useState(() => Date.now());
  const seenRef = useRef<Set<string> | null>(null);
  const readRef = useRef<Set<string>>(new Set());
  const btnRef = useRef<HTMLButtonElement>(null);
  const boxRef = useRef<HTMLDivElement>(null);
  const timers = useRef(new Map<string, ReturnType<typeof setTimeout>>());

  const dismissToast = useCallback((key: string) => {
    setToasts((cur) => cur.filter((t) => alertKey(t) !== key));
    const timer = timers.current.get(key);
    if (timer) clearTimeout(timer);
    timers.current.delete(key);
  }, []);

  const showToasts = useCallback((fresh: Alert[]) => {
    if (!fresh.length) return;
    setToasts((cur) => [...cur, ...fresh].slice(-MAX_TOASTS));
    for (const a of fresh) {
      const key = alertKey(a);
      timers.current.set(key, setTimeout(() => dismissToast(key), TOAST_MS));
    }
  }, [dismissToast]);

  const poll = useCallback(async (signal?: AbortSignal) => {
    if (typeof document !== "undefined" && document.hidden) return;
    try {
      const list = await api.listAlerts(signal);
      if (!seenRef.current) {
        seenRef.current = loadSet("session", SEEN_KEY);
        readRef.current = loadSet("local", READ_KEY);
        setReadLocal(new Set(readRef.current));
      }
      const at = Date.now();
      const fresh = pickNewAlerts(list, seenRef.current, readRef.current, at);
      for (const a of list) seenRef.current.add(alertKey(a));
      saveSet("session", SEEN_KEY, seenRef.current);
      setItems(sortAlerts(list));
      setNow(at);
      setLoadError("");
      showToasts(fresh);
    } catch (err) {
      if (signal?.aborted) return;
      console.warn("alerts poll failed", err);
      setLoadError("โหลดการแจ้งเตือนไม่ได้ จะลองใหม่อัตโนมัติ");
    }
  }, [showToasts]);

  // poll every 30 s, right away when the tab becomes visible, after login/logout and after a new subscription
  useEffect(() => {
    const ctrl = new AbortController();
    const run = () => void poll(ctrl.signal);
    const first = setTimeout(run, 0);
    const every = setInterval(run, ALERT_POLL_MS);
    const onVisible = () => { if (!document.hidden) run(); };
    document.addEventListener("visibilitychange", onVisible);
    window.addEventListener(AUTH_EVENT, run);
    window.addEventListener(ALERTS_REFRESH_EVENT, run);
    const pending = timers.current;
    return () => {
      ctrl.abort();
      clearTimeout(first);
      clearInterval(every);
      document.removeEventListener("visibilitychange", onVisible);
      window.removeEventListener(AUTH_EVENT, run);
      window.removeEventListener(ALERTS_REFRESH_EVENT, run);
      pending.forEach(clearTimeout);
      pending.clear();
    };
  }, [poll]);

  // close the dropdown on Escape (focus back to the bell) or on a click outside it
  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        setOpen(false);
        btnRef.current?.focus();
      }
    };
    const onDown = (e: MouseEvent) => {
      if (boxRef.current && !boxRef.current.contains(e.target as Node)) setOpen(false);
    };
    document.addEventListener("keydown", onKey);
    document.addEventListener("mousedown", onDown);
    return () => {
      document.removeEventListener("keydown", onKey);
      document.removeEventListener("mousedown", onDown);
    };
  }, [open]);

  const markRead = (targets: Alert[]) => {
    const unread = targets.filter((a) => isUnread(a, readRef.current));
    if (!unread.length) return;
    for (const a of unread) readRef.current.add(alertKey(a));
    saveSet("local", READ_KEY, readRef.current);
    setReadLocal(new Set(readRef.current));
    if (!getToken()) return; // guests keep read state in this browser only
    for (const a of unread) {
      api.markAlertRead(a.id).catch((err: unknown) => console.warn("mark alert read failed", a.id, err));
    }
  };

  const count = unreadCount(items, readLocal);
  const label = count ? `การแจ้งเตือน ยังไม่อ่าน ${count} รายการ` : "การแจ้งเตือน";

  return (
    <div className="alerts" ref={boxRef}>
      <button
        ref={btnRef}
        type="button"
        className="bell"
        aria-label={label}
        title={label}
        aria-expanded={open}
        aria-controls="alerts-panel"
        onClick={() => {
          setOpen((o) => !o);
          setNow(Date.now());
        }}
        data-testid="nav-alerts-button"
      >
        <Icon id="i-bell" />
        {count > 0 && <span className="bell-n" aria-hidden="true" data-testid="nav-alerts-count">{count > 99 ? "99+" : count}</span>}
      </button>

      {open && (
        <div className="al-panel" id="alerts-panel" role="region" aria-label="การแจ้งเตือน" data-testid="nav-alerts-panel">
          <div className="al-head">
            <b>การแจ้งเตือน</b>
            {count > 0 && (
              <button type="button" className="al-all" onClick={() => markRead(items)} data-testid="nav-alerts-read-all">
                อ่านทั้งหมด
              </button>
            )}
          </div>
          {loadError && <p className="err-box" role="alert">{loadError}</p>}
          {!items.length && !loadError && <p className="muted al-empty">ยังไม่มีการแจ้งเตือน กด “ติดตามจุดนี้” บนการ์ดกล้องในแชทเพื่อรับแจ้งเมื่อรถติด</p>}
          {items.length > 0 && (
            <ul className="al-list" data-testid="nav-alerts-list">
              {items.slice(0, 20).map((a) => {
                const unread = isUnread(a, readLocal);
                return (
                  <li key={alertKey(a)}>
                    <button
                      type="button"
                      className={`al-item${unread ? " unread" : ""}`}
                      onClick={() => markRead([a])}
                      aria-label={`${a.message || a.place}${unread ? " (ยังไม่อ่าน กดเพื่อทำเครื่องหมายว่าอ่านแล้ว)" : ""}`}
                      data-testid="nav-alerts-item"
                    >
                      <AlertThumb alert={a} />
                      <AlertText alert={a} now={now} />
                      {unread && <span className="al-dot" aria-hidden="true" />}
                    </button>
                  </li>
                );
              })}
            </ul>
          )}
        </div>
      )}

      <div className="toasts" aria-live="polite" aria-relevant="additions" data-testid="alerts-toasts">
        {toasts.map((t) => (
          <div key={alertKey(t)} className={`toast ${t.kind}`} data-testid="alerts-toast">
            <AlertThumb alert={t} />
            <AlertText alert={t} now={now} />
            <button
              type="button"
              className="toast-x"
              aria-label="ปิดการแจ้งเตือนนี้"
              onClick={() => dismissToast(alertKey(t))}
              data-testid="alerts-toast-close"
            >
              <Icon id="i-close" />
            </button>
          </div>
        ))}
      </div>
    </div>
  );
}
