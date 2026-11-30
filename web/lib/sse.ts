/**
 * Server-Sent Events parsing for the ThaiOne chat stream.
 *
 * The chat endpoint is a POST that needs an Authorization header, so the
 * browser EventSource API cannot be used. Instead the response body is read as
 * a ReadableStream and fed through SSEParser, which keeps partial lines between
 * reads (an event can be split across any number of network chunks).
 */

export interface SSEMessage {
  event: string;
  data: string;
  id?: string;
}

/** Incremental SSE parser (WHATWG event-stream rules, minus `retry`). */
export class SSEParser {
  private buffer = "";
  private eventName = "";
  private dataLines: string[] = [];
  private lastId: string | undefined;

  /** Feed a decoded text chunk; returns the events completed by this chunk. */
  feed(chunk: string): SSEMessage[] {
    this.buffer += chunk;
    const out: SSEMessage[] = [];
    let newline = this.findLineEnd();
    while (newline) {
      const line = this.buffer.slice(0, newline.index);
      this.buffer = this.buffer.slice(newline.index + newline.length);
      const message = this.processLine(line);
      if (message) out.push(message);
      newline = this.findLineEnd();
    }
    return out;
  }

  /** Call at end of stream: dispatches a final event that had no blank line. */
  flush(): SSEMessage[] {
    const out: SSEMessage[] = [];
    if (this.buffer.length > 0) {
      const message = this.processLine(this.buffer);
      this.buffer = "";
      if (message) out.push(message);
    }
    const last = this.dispatch();
    if (last) out.push(last);
    return out;
  }

  private findLineEnd(): { index: number; length: number } | null {
    for (let i = 0; i < this.buffer.length; i++) {
      const c = this.buffer[i];
      if (c === "\n") return { index: i, length: 1 };
      if (c === "\r") {
        // a lone \r at the very end may be the first half of \r\n: wait for more
        if (i === this.buffer.length - 1) return null;
        return { index: i, length: this.buffer[i + 1] === "\n" ? 2 : 1 };
      }
    }
    return null;
  }

  private processLine(line: string): SSEMessage | null {
    if (line === "") return this.dispatch();
    if (line.startsWith(":")) return null; // comment / keep-alive
    const colon = line.indexOf(":");
    const field = colon === -1 ? line : line.slice(0, colon);
    let value = colon === -1 ? "" : line.slice(colon + 1);
    if (value.startsWith(" ")) value = value.slice(1);
    if (field === "event") this.eventName = value;
    else if (field === "data") this.dataLines.push(value);
    else if (field === "id") this.lastId = value;
    return null;
  }

  private dispatch(): SSEMessage | null {
    if (this.dataLines.length === 0) {
      this.eventName = "";
      return null;
    }
    const message: SSEMessage = {
      event: this.eventName || "message",
      data: this.dataLines.join("\n"),
    };
    if (this.lastId !== undefined) message.id = this.lastId;
    this.eventName = "";
    this.dataLines = [];
    return message;
  }
}

/** Reads a byte stream and yields complete SSE messages. */
export async function* readSSE(
  body: ReadableStream<Uint8Array>,
): AsyncGenerator<SSEMessage> {
  const reader = body.getReader();
  const decoder = new TextDecoder();
  const parser = new SSEParser();
  try {
    while (true) {
      const { value, done } = await reader.read();
      if (done) break;
      for (const m of parser.feed(decoder.decode(value, { stream: true }))) yield m;
    }
    for (const m of parser.feed(decoder.decode())) yield m;
    for (const m of parser.flush()) yield m;
  } finally {
    reader.releaseLock();
  }
}

/* ---------- typed chat events (binding contract with the Go API) ---------- */

export interface ChatSource {
  id: number | string;
  title: string;
  agency: string;
  days?: number | string | null;
  fee?: number | string | null;
}

export interface CctvObservation {
  camera_id: string;
  location_name: string;
  observed_at: string;
  vehicle_count: number;
  person_count: number;
  congestion_level: string;
  events?: unknown;
}

export type CongestionLevel = "low" | "medium" | "high" | "severe";

export interface CctvAssessment {
  congestion_level: CongestionLevel | string;
  vehicle_estimate: number;
  standing_water: boolean;
  summary: string;
}

/** A camera the orchestrator looked at for this answer (frame_url is relative to the API origin). */
export interface CctvCamera {
  key: string;
  name_th: string;
  location: string;
  lat?: number | null;
  lng?: number | null;
  frame_url: string;
  captured_at: string;
  assessment: CctvAssessment | null;
}

export type FloodLevel = "normal" | "warning" | "critical" | "unknown";

export interface FloodStation {
  code: string;
  name_th: string;
  flood_level: FloodLevel | string;
  level_m?: number | null;
  warning_m?: number | null;
  critical_m?: number | null;
  measured_at: string;
}

export const TRACE_STEPS = ["classify", "retrieve", "generate"] as const;
export type TraceStep = (typeof TRACE_STEPS)[number];
export type TraceStatus = "start" | "done" | "error";

/** One step of the classify, retrieve, generate pipeline, streamed while the answer is built. */
export interface TraceEvent {
  step: TraceStep | (string & {});
  status: TraceStatus;
  detail: string;
  ms?: number;
  data?: Record<string, unknown>;
}

export interface FormDraft {
  template_id: number | string;
  template_title: string;
  data: Record<string, string>;
  missing_fields: string[];
}

export interface ApiErrorBody {
  code: string;
  message: string;
}

export type ChatEvent =
  | { type: "token"; text: string }
  | { type: "sources"; sources: ChatSource[] }
  | { type: "trace"; trace: TraceEvent }
  | { type: "cctv"; observations: CctvObservation[]; cameras: CctvCamera[] }
  | { type: "flood"; stations: FloodStation[] }
  | { type: "form_draft"; draft: FormDraft }
  | { type: "done"; session_id: string }
  | { type: "error"; code: string; message: string };

function parseJson(data: string): Record<string, unknown> | null {
  try {
    const v: unknown = JSON.parse(data);
    return v && typeof v === "object" ? (v as Record<string, unknown>) : null;
  } catch {
    return null;
  }
}

const isObject = (v: unknown): v is Record<string, unknown> => !!v && typeof v === "object" && !Array.isArray(v);
const str = (v: unknown) => (v === null || v === undefined ? "" : String(v));
const num = (v: unknown): number | null => (typeof v === "number" && Number.isFinite(v) ? v : null);
const objects = (v: unknown): Record<string, unknown>[] => (Array.isArray(v) ? v.filter(isObject) : []);

function toTrace(body: Record<string, unknown>): TraceEvent | null {
  if (typeof body.step !== "string" || !body.step) return null;
  const status: TraceStatus = body.status === "start" || body.status === "error" ? body.status : "done";
  const trace: TraceEvent = { step: body.step, status, detail: str(body.detail) };
  const ms = num(body.ms);
  if (ms !== null) trace.ms = ms;
  if (isObject(body.data)) trace.data = body.data;
  return trace;
}

function toAssessment(v: unknown): CctvAssessment | null {
  if (!isObject(v)) return null;
  return {
    congestion_level: str(v.congestion_level) || "unknown",
    vehicle_estimate: num(v.vehicle_estimate) ?? 0,
    standing_water: v.standing_water === true,
    summary: str(v.summary),
  };
}

function toCameras(v: unknown): CctvCamera[] {
  return objects(v)
    .filter((c) => typeof c.key === "string" && c.key)
    .map((c) => ({
      key: String(c.key),
      name_th: str(c.name_th) || String(c.key),
      location: str(c.location),
      lat: num(c.lat),
      lng: num(c.lng),
      frame_url: str(c.frame_url),
      captured_at: str(c.captured_at),
      assessment: toAssessment(c.assessment),
    }));
}

function toStations(v: unknown): FloodStation[] {
  return objects(v)
    .filter((s) => typeof s.code === "string" && s.code)
    .map((s) => ({
      code: String(s.code),
      name_th: str(s.name_th) || String(s.code),
      flood_level: str(s.flood_level) || "unknown",
      level_m: num(s.level_m),
      warning_m: num(s.warning_m),
      critical_m: num(s.critical_m),
      measured_at: str(s.measured_at),
    }));
}

/** Converts a raw SSE message into a typed chat event; unknown events give null. */
export function toChatEvent(message: SSEMessage): ChatEvent | null {
  const body = parseJson(message.data);
  if (!body) {
    if (message.event === "error") {
      return { type: "error", code: "stream_error", message: message.data };
    }
    return null;
  }
  switch (message.event) {
    case "token":
      return { type: "token", text: String(body.text ?? "") };
    case "sources":
      return { type: "sources", sources: (body.sources as ChatSource[]) ?? [] };
    case "trace": {
      const trace = toTrace(body);
      return trace ? { type: "trace", trace } : null;
    }
    case "cctv":
      return {
        type: "cctv",
        observations: Array.isArray(body.observations) ? (body.observations as CctvObservation[]) : [],
        cameras: toCameras(body.cameras),
      };
    case "flood":
      return { type: "flood", stations: toStations(body.stations) };
    case "form_draft":
      return {
        type: "form_draft",
        draft: {
          template_id: body.template_id as FormDraft["template_id"],
          template_title: String(body.template_title ?? ""),
          data: (body.data as Record<string, string>) ?? {},
          missing_fields: (body.missing_fields as string[]) ?? [],
        },
      };
    case "done":
      return { type: "done", session_id: String(body.session_id ?? "") };
    case "error":
      return {
        type: "error",
        code: String(body.code ?? "stream_error"),
        message: String(body.message ?? "เกิดข้อผิดพลาด"),
      };
    default:
      return null;
  }
}

/** Reads a chat response body and calls `onEvent` for each typed event, in order. */
export async function consumeChatStream(
  body: ReadableStream<Uint8Array>,
  onEvent: (event: ChatEvent) => void,
): Promise<void> {
  for await (const message of readSSE(body)) {
    const event = toChatEvent(message);
    if (event) onEvent(event);
  }
}
