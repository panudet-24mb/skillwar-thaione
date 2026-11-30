import { describe, expect, it } from "vitest";
import { pickNewAlerts, relativeTimeTh, sortAlerts, unreadCount } from "./alerts";
import type { Alert } from "./api";

const NOW = Date.parse("2026-11-30T06:00:00Z");

function alertAt(id: number, minutesAgo: number, extra: Partial<Alert> = {}): Alert {
  return {
    id,
    kind: "traffic",
    place: "อโศก",
    level: "high",
    message: "ตอนนี้อโศกรถติดนะ",
    camera_key: "asok",
    frame_url: "/api/v1/cctv/frames/asok",
    observed_at: new Date(NOW - minutesAgo * 60_000).toISOString(),
    created_at: new Date(NOW - minutesAgo * 60_000).toISOString(),
    read: false,
    public: false,
    ...extra,
  };
}

describe("pickNewAlerts", () => {
  it("returns unseen, unread, recent alerts oldest first", () => {
    const items = [alertAt(3, 1), alertAt(2, 5), alertAt(1, 10)];
    expect(pickNewAlerts(items, new Set(), new Set(), NOW).map((a) => a.id)).toEqual([1, 2, 3]);
  });

  it("skips alerts already seen, read on the server or in this browser, and old ones", () => {
    const items = [
      alertAt(1, 2),
      alertAt(2, 2, { read: true }),
      alertAt(3, 2),
      alertAt(4, 45),
      alertAt(5, 2, { created_at: "not a date" }),
      alertAt(6, 2),
    ];
    const fresh = pickNewAlerts(items, new Set(["1"]), new Set(["3"]), NOW);
    expect(fresh.map((a) => a.id)).toEqual([6]);
  });
});

describe("unreadCount / sortAlerts / relativeTimeTh", () => {
  it("counts alerts unread on the server and not read locally", () => {
    const items = [alertAt(1, 1), alertAt(2, 1, { read: true }), alertAt(3, 1)];
    expect(unreadCount(items, new Set())).toBe(2);
    expect(unreadCount(items, new Set(["3"]))).toBe(1);
  });

  it("sorts newest first without changing the input", () => {
    const items = [alertAt(1, 10), alertAt(2, 1)];
    expect(sortAlerts(items).map((a) => a.id)).toEqual([2, 1]);
    expect(items.map((a) => a.id)).toEqual([1, 2]);
  });

  it("formats relative Thai time", () => {
    expect(relativeTimeTh(new Date(NOW - 10_000).toISOString(), NOW)).toBe("เมื่อสักครู่");
    expect(relativeTimeTh(new Date(NOW - 3 * 60_000).toISOString(), NOW)).toContain("3");
    expect(relativeTimeTh("bad", NOW)).toBe("bad");
  });
});
