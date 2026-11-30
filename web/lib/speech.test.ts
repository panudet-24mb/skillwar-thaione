import { afterEach, describe, expect, it, vi } from "vitest";
import { API_BASE } from "./api";
import { chunkForSpeech, cleanForSpeech, fetchVoice, VOICE_CHUNK } from "./speech";

describe("cleanForSpeech", () => {
  it("drops the source line and [S1] tags", () => {
    const reply = "ทำบัตรใหม่ใช้ทะเบียนบ้าน [S1] ค่าธรรมเนียม 100 บาท [S2]\nที่มา: [S1] การขอมีบัตรประจำตัวประชาชน (กรมการปกครอง)";
    expect(cleanForSpeech(reply)).toBe("ทำบัตรใหม่ใช้ทะเบียนบ้าน ค่าธรรมเนียม 100 บาท");
  });

  it("drops a bold or inline source and markdown marks", () => {
    expect(cleanForSpeech("**ขั้นตอน** ยื่นที่อำเภอ\n**ที่มา:** คู่มือประชาชน")).toBe("ขั้นตอน ยื่นที่อำเภอ");
    expect(cleanForSpeech("ไปที่เขตได้เลยค่ะ ที่มา: คู่มือสำหรับประชาชน")).toBe("ไปที่เขตได้เลยค่ะ");
    expect(cleanForSpeech("แหล่งที่มา: สำนักงาน ก.พ.ร.")).toBe("");
  });

  it("keeps link text and removes bare URLs", () => {
    expect(cleanForSpeech("ดู [info.go.th](https://info.go.th) หรือ https://example.go.th/x")).toBe("ดู info.go.th หรือ");
  });

  it("keeps words that only contain ที่มา without a colon", () => {
    expect(cleanForSpeech("ข้อมูลที่มาจากกล้อง CCTV")).toBe("ข้อมูลที่มาจากกล้อง CCTV");
  });
});

describe("chunkForSpeech for the voice", () => {
  it("keeps every chunk under the /tts limit", () => {
    const parts = chunkForSpeech(Array(200).fill("ทดสอบเสียง").join(" "), VOICE_CHUNK);
    expect(parts.length).toBeGreaterThan(1);
    expect(parts.every((p) => p.length <= VOICE_CHUNK)).toBe(true);
  });
});

describe("fetchVoice", () => {
  afterEach(() => vi.unstubAllGlobals());

  it("posts the text to /tts and returns the MP3", async () => {
    const fetchMock = vi.fn().mockResolvedValue(new Response(new Blob(["ID3"], { type: "audio/mpeg" }), { status: 200 }));
    vi.stubGlobal("fetch", fetchMock);
    const blob = await fetchVoice("สวัสดีค่ะ");
    expect(blob.size).toBe(3);
    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toBe(`${API_BASE}/tts`);
    expect(init.method).toBe("POST");
    expect(JSON.parse(init.body)).toEqual({ text: "สวัสดีค่ะ" });
  });

  it("throws on an error status so the caller falls back to speechSynthesis", async () => {
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(new Response('{"code":"tts_unavailable"}', { status: 503 })));
    await expect(fetchVoice("hi")).rejects.toThrow("tts 503");
  });
});
