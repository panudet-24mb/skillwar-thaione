/**
 * Turns the streamed `trace` events of one answer into the three-step view
 * "① จำแนกคำถาม · ② ค้นข้อมูล · ③ สร้างคำตอบ" shown under the answer.
 */
import { TRACE_STEPS, type TraceEvent } from "./sse";

export type StepState = "pending" | "running" | "done" | "error";

export interface PipelineStep {
  step: string;
  label: string;
  marker: string;
  state: StepState;
  detail: string;
  ms?: number;
}

export const STEP_LABEL_TH: Record<string, string> = {
  classify: "จำแนกคำถาม",
  retrieve: "ค้นข้อมูล",
  generate: "สร้างคำตอบ",
};

const MARKERS = ["①", "②", "③", "④", "⑤", "⑥"];

const stateOf = (status: TraceEvent["status"]): StepState =>
  status === "start" ? "running" : status === "error" ? "error" : "done";

/**
 * Latest state per step: the three known steps always appear (pending until
 * their first event), any extra step the API adds is appended in arrival order.
 * When the stream has ended, a step still marked running is shown as done.
 */
export function summarizeTrace(trace: TraceEvent[], streaming: boolean): PipelineStep[] {
  const order: string[] = [...TRACE_STEPS];
  for (const t of trace) if (!order.includes(t.step)) order.push(t.step);
  return order.map((step, i) => {
    const events = trace.filter((t) => t.step === step);
    const last = events[events.length - 1];
    const base = { step, label: STEP_LABEL_TH[step] ?? step, marker: MARKERS[i] ?? `${i + 1}.` };
    if (!last) return { ...base, state: "pending" as const, detail: "" };
    let state = stateOf(last.status);
    if (state === "running" && !streaming) state = "done";
    const detail = last.detail || events.map((e) => e.detail).filter(Boolean).pop() || "";
    const ms = last.ms ?? events.map((e) => e.ms).filter((m) => m !== undefined).pop();
    return ms === undefined ? { ...base, state, detail } : { ...base, state, detail, ms };
  });
}

/** "320 ms" under a second, "1.4 วิ" above. */
export function formatMs(ms: number): string {
  if (ms < 1000) return `${Math.round(ms)} ms`;
  return `${(ms / 1000).toFixed(ms < 10000 ? 1 : 0)} วิ`;
}

/** Short Thai text for a trace event's data object, e.g. "intents: traffic, flood · place: อโศก". */
export function describeData(data: Record<string, unknown> | undefined): string {
  if (!data) return "";
  return Object.entries(data)
    .filter(([, v]) => v !== null && v !== undefined && v !== "")
    .map(([k, v]) => {
      const value = Array.isArray(v)
        ? v.map((x) => (typeof x === "object" ? JSON.stringify(x) : String(x))).join(", ")
        : typeof v === "object"
          ? JSON.stringify(v)
          : String(v);
      return `${k}: ${value}`;
    })
    .join(" · ");
}
