/** Pure helpers for the alerts bell (polling, unread count, which alerts get a toast). */
import type { Alert } from "./api";

export const ALERT_POLL_MS = 30_000;
/** Only alerts created this recently get a toast; older unread ones stay in the list. */
export const TOAST_MAX_AGE_MS = 30 * 60 * 1000;

const time = (iso: string | null | undefined) => {
  const t = iso ? Date.parse(iso) : NaN;
  return Number.isNaN(t) ? null : t;
};

export const alertKey = (a: Pick<Alert, "id">) => String(a.id);

export const isUnread = (a: Alert, readLocal: ReadonlySet<string>) => !a.read && !readLocal.has(alertKey(a));

export function unreadCount(items: Alert[], readLocal: ReadonlySet<string>): number {
  return items.filter((a) => isUnread(a, readLocal)).length;
}

/** Alerts that arrived since the last poll and deserve a toast, oldest first. */
export function pickNewAlerts(
  items: Alert[],
  seen: ReadonlySet<string>,
  readLocal: ReadonlySet<string>,
  now: number,
): Alert[] {
  return items
    .filter((a) => !seen.has(alertKey(a)) && isUnread(a, readLocal))
    .filter((a) => {
      const created = time(a.created_at);
      return created !== null && now - created <= TOAST_MAX_AGE_MS;
    })
    .sort((a, b) => (time(a.created_at) ?? 0) - (time(b.created_at) ?? 0));
}

/** Newest first, by created_at. */
export function sortAlerts(items: Alert[]): Alert[] {
  return [...items].sort((a, b) => (time(b.created_at) ?? 0) - (time(a.created_at) ?? 0));
}

const RTF = typeof Intl !== "undefined" && "RelativeTimeFormat" in Intl
  ? new Intl.RelativeTimeFormat("th", { numeric: "auto" })
  : null;

/** "เมื่อสักครู่", "3 นาทีที่แล้ว", "2 ชั่วโมงที่ผ่านมา"; falls back to the raw text when unparseable. */
export function relativeTimeTh(iso: string | null | undefined, now: number): string {
  const t = time(iso);
  if (t === null) return iso ?? "";
  const sec = Math.round((t - now) / 1000);
  if (Math.abs(sec) < 45) return "เมื่อสักครู่";
  if (!RTF) return new Date(t).toLocaleString("th-TH");
  const min = Math.round(sec / 60);
  if (Math.abs(min) < 60) return RTF.format(min, "minute");
  const hr = Math.round(min / 60);
  if (Math.abs(hr) < 24) return RTF.format(hr, "hour");
  return RTF.format(Math.round(hr / 24), "day");
}
