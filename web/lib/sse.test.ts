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
