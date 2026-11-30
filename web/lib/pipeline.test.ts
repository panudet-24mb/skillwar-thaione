import { describe, expect, it } from "vitest";
import { describeData, formatMs, summarizeTrace } from "./pipeline";
import type { TraceEvent } from "./sse";

describe("summarizeTrace", () => {
  it("shows the three steps as pending before any trace arrives", () => {
    expect(summarizeTrace([], true).map((s) => [s.marker, s.label, s.state])).toEqual([
      ["①", "จำแนกคำถาม", "pending"],
      ["②", "ค้นข้อมูล", "pending"],
      ["③", "สร้างคำตอบ", "pending"],
    ]);
  });

  it("keeps the latest state, detail and ms per step while streaming", () => {
    const trace: TraceEvent[] = [
      { step: "classify", status: "start", detail: "กำลังจำแนก" },
      { step: "classify", status: "done", detail: "traffic · อโศก", ms: 410 },
      { step: "retrieve", status: "start", detail: "ดึงภาพกล้องอโศก" },
    ];
    const [classify, retrieve, generate] = summarizeTrace(trace, true);
    expect(classify).toMatchObject({ state: "done", detail: "traffic · อโศก", ms: 410 });
    expect(retrieve).toMatchObject({ state: "running", detail: "ดึงภาพกล้องอโศก" });
    expect(retrieve.ms).toBeUndefined();
    expect(generate.state).toBe("pending");
  });

  it("closes a still-running step once the stream ended, marks errors and appends unknown steps", () => {
    const trace: TraceEvent[] = [
      { step: "retrieve", status: "start", detail: "ค้น" },
      { step: "generate", status: "error", detail: "โมเดลไม่ตอบ", ms: 30000 },
      { step: "tools", status: "done", detail: "เรียก tool", ms: 5 },
    ];
    const steps = summarizeTrace(trace, false);
    expect(steps.map((s) => s.state)).toEqual(["pending", "done", "error", "done"]);
    expect(steps[3]).toMatchObject({ step: "tools", label: "tools", marker: "④" });
  });
});

describe("formatMs / describeData", () => {
  it("formats durations", () => {
    expect(formatMs(412.4)).toBe("412 ms");
    expect(formatMs(1450)).toBe("1.4 วิ");
    expect(formatMs(12500)).toBe("13 วิ");
  });

  it("describes a data object and skips empty values", () => {
    expect(describeData({ intents: ["traffic", "flood"], place: "อโศก", empty: "", none: null })).toBe(
      "intents: traffic, flood · place: อโศก",
    );
    expect(describeData(undefined)).toBe("");
  });
});
