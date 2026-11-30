import { describe, expect, it } from "vitest";
import { SSEParser, consumeChatStream, readSSE, toChatEvent, type ChatEvent } from "./sse";

/** Builds a byte stream that delivers the given string pieces as separate reads. */
function streamOf(pieces: string[]): ReadableStream<Uint8Array> {
  const enc = new TextEncoder();
  return new ReadableStream<Uint8Array>({
    start(controller) {
      for (const p of pieces) controller.enqueue(enc.encode(p));
      controller.close();
    },
  });
}

describe("SSEParser", () => {
  it("parses several events in one chunk", () => {
    const parser = new SSEParser();
    const events = parser.feed(
      'event: token\ndata: {"text":"สวัส"}\n\nevent: token\ndata: {"text":"ดีค่ะ"}\n\n',
    );
    expect(events).toEqual([
      { event: "token", data: '{"text":"สวัส"}' },
      { event: "token", data: '{"text":"ดีค่ะ"}' },
    ]);
  });

  it("keeps partial lines between feeds, including a split \\r\\n", () => {
    const parser = new SSEParser();
    expect(parser.feed("event: do")).toEqual([]);
    expect(parser.feed('ne\r')).toEqual([]);
    expect(parser.feed('\ndata: {"session_id":"s1"}\r\n\r\n')).toEqual([
      { event: "done", data: '{"session_id":"s1"}' },
    ]);
  });

  it("ignores comments, joins multi-line data and defaults the event name", () => {
    const parser = new SSEParser();
    expect(parser.feed(": keep-alive\ndata: a\ndata: b\n\n")).toEqual([{ event: "message", data: "a\nb" }]);
  });

  it("flushes a last event that has no trailing blank line", () => {
    const parser = new SSEParser();
    parser.feed('event: done\ndata: {"session_id":"x"}');
    expect(parser.flush()).toEqual([{ event: "done", data: '{"session_id":"x"}' }]);
  });
});

describe("readSSE / consumeChatStream", () => {
  it("parses multi-event chunks split across reads", async () => {
    const wire =
      'event: token\ndata: {"text":"ทำบัตร"}\n\n' +
      'event: sources\ndata: {"sources":[{"id":7,"title":"การขอมีบัตรประจำตัวประชาชน","agency":"กรมการปกครอง","days":"1 วัน","fee":"20 บาท"}]}\n\n' +
      'event: form_draft\ndata: {"template_id":2,"template_title":"คำร้องทั่วไป","data":{"name":"สมชาย"},"missing_fields":["address"]}\n\n' +
      'event: done\ndata: {"session_id":"abc"}\n\n';
    // split at awkward places: inside a field name, inside JSON, and between \n\n
    const pieces = [wire.slice(0, 9), wire.slice(9, 40), wire.slice(40, 41), wire.slice(41, 150), wire.slice(150)];

    const events: ChatEvent[] = [];
    await consumeChatStream(streamOf(pieces), (e) => events.push(e));

    expect(events.map((e) => e.type)).toEqual(["token", "sources", "form_draft", "done"]);
    expect(events[0]).toEqual({ type: "token", text: "ทำบัตร" });
    expect(events[1]).toMatchObject({ type: "sources", sources: [{ id: 7, agency: "กรมการปกครอง" }] });
    expect(events[2]).toEqual({
      type: "form_draft",
      draft: { template_id: 2, template_title: "คำร้องทั่วไป", data: { name: "สมชาย" }, missing_fields: ["address"] },
    });
    expect(events[3]).toEqual({ type: "done", session_id: "abc" });
  });

  it("decodes a Thai character split across two byte reads", async () => {
    const bytes = new TextEncoder().encode('event: token\ndata: {"text":"ช้าง"}\n\n');
    const stream = new ReadableStream<Uint8Array>({
      start(c) {
        c.enqueue(bytes.slice(0, 27)); // cuts through a 3-byte UTF-8 sequence
        c.enqueue(bytes.slice(27));
        c.close();
      },
    });
    const out = [];
    for await (const m of readSSE(stream)) out.push(toChatEvent(m));
    expect(out).toEqual([{ type: "token", text: "ช้าง" }]);
  });

  it("handles an error event", async () => {
    const events: ChatEvent[] = [];
    await consumeChatStream(
      streamOf(['event: token\ndata: {"text":"ก"}\n\n', 'event: error\ndata: {"code":"ai_unavailable","message":"โมเดลไม่พร้อม"}\n\n']),
      (e) => events.push(e),
    );
    expect(events[1]).toEqual({ type: "error", code: "ai_unavailable", message: "โมเดลไม่พร้อม" });
  });

  it("turns a non-JSON error payload into an error event and skips unknown events", () => {
    expect(toChatEvent({ event: "error", data: "upstream timeout" })).toEqual({
      type: "error",
      code: "stream_error",
      message: "upstream timeout",
    });
    expect(toChatEvent({ event: "ping", data: "{}" })).toBeNull();
  });
});

describe("orchestration events (trace, cctv cameras, flood)", () => {
  const camera = {
    key: "asok",
    name_th: "แยกอโศก",
    location: "ถนนสุขุมวิท",
    lat: 13.737,
    lng: 100.56,
    frame_url: "/api/v1/cctv/frames/asok",
    captured_at: "2026-11-30T06:00:00Z",
    assessment: { congestion_level: "high", vehicle_estimate: 42, standing_water: false, summary: "รถหนาแน่นช่วงแยก" },
  };

  it("parses trace events for all three steps, keeping ms and data", async () => {
    const wire =
      'event: trace\ndata: {"step":"classify","status":"start","detail":"กำลังจำแนกคำถาม"}\n\n' +
      'event: trace\ndata: {"step":"classify","status":"done","detail":"traffic","ms":412,"data":{"intents":["traffic"],"place":"อโศก"}}\n\n' +
      'event: trace\ndata: {"step":"retrieve","status":"done","detail":"กล้อง 1 ตัว","ms":880}\n\n' +
      'event: trace\ndata: {"step":"generate","status":"error","detail":"โมเดลไม่ตอบ"}\n\n';
    const events: ChatEvent[] = [];
    await consumeChatStream(streamOf([wire.slice(0, 70), wire.slice(70)]), (e) => events.push(e));

    expect(events.map((e) => (e.type === "trace" ? `${e.trace.step}:${e.trace.status}` : e.type))).toEqual([
      "classify:start", "classify:done", "retrieve:done", "generate:error",
    ]);
    expect(events[0]).toEqual({ type: "trace", trace: { step: "classify", status: "start", detail: "กำลังจำแนกคำถาม" } });
    expect(events[1]).toEqual({
      type: "trace",
      trace: { step: "classify", status: "done", detail: "traffic", ms: 412, data: { intents: ["traffic"], place: "อโศก" } },
    });
  });

  it("drops a trace without a step and treats an unknown status as done", () => {
    expect(toChatEvent({ event: "trace", data: '{"status":"start","detail":"x"}' })).toBeNull();
    expect(toChatEvent({ event: "trace", data: '{"step":"retrieve","status":"weird","ms":"12"}' })).toEqual({
      type: "trace",
      trace: { step: "retrieve", status: "done", detail: "" },
    });
  });

  it("parses the extended cctv event with cameras and keeps the old observations", () => {
    const observation = {
      camera_id: "cam-01", location_name: "อโศก", observed_at: "2026-11-30T05:59:00Z",
      vehicle_count: 30, person_count: 4, congestion_level: "high",
    };
    const event = toChatEvent({ event: "cctv", data: JSON.stringify({ observations: [observation], cameras: [camera] }) });
    expect(event).toEqual({ type: "cctv", observations: [observation], cameras: [camera] });
  });

  it("still accepts the old cctv event without cameras, and skips a camera without a key", () => {
    expect(toChatEvent({ event: "cctv", data: '{"observations":[]}' })).toEqual({ type: "cctv", observations: [], cameras: [] });
    const event = toChatEvent({
      event: "cctv",
      data: JSON.stringify({ cameras: [{ name_th: "ไม่มี key" }, { ...camera, assessment: null }] }),
    });
    expect(event).toMatchObject({ type: "cctv", observations: [], cameras: [{ key: "asok", assessment: null }] });
  });

  it("parses the flood event and fills missing fields", () => {
    const event = toChatEvent({
      event: "flood",
      data: JSON.stringify({
        stations: [
          { code: "C29", name_th: "สะพานพระราม 7", flood_level: "warning", level_m: 2.1, warning_m: 2.0, critical_m: 2.5, measured_at: "2026-11-30T05:00:00Z" },
          { code: "X1", flood_level: "critical" },
          { name_th: "ไม่มีรหัส" },
        ],
      }),
    });
    expect(event).toEqual({
      type: "flood",
      stations: [
        { code: "C29", name_th: "สะพานพระราม 7", flood_level: "warning", level_m: 2.1, warning_m: 2.0, critical_m: 2.5, measured_at: "2026-11-30T05:00:00Z" },
        { code: "X1", name_th: "X1", flood_level: "critical", level_m: null, warning_m: null, critical_m: null, measured_at: "" },
      ],
    });
    expect(toChatEvent({ event: "flood", data: "{}" })).toEqual({ type: "flood", stations: [] });
  });
});
