import { describe, expect, it, vi } from "vitest";
import { ApiError, apiAssetUrl, createApiClient, type LoginResponse, type ServiceRequest } from "./api";

const BASE = "http://api.test/api/v1";

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });
}

function headerOf(init: RequestInit | undefined, name: string): string | undefined {
  return (init?.headers as Record<string, string> | undefined)?.[name];
}

const sampleRequest: ServiceRequest = {
  id: 5,
  request_no: "TH1-20261130-0001",
  service: "คำร้องทั่วไป",
  status: "submitted",
  created_at: "2026-11-30T03:00:00Z",
  updated_at: "2026-11-30T03:00:00Z",
};

describe("createApiClient", () => {
  it("attaches the bearer token and JSON body", async () => {
    const fetchImpl = vi.fn(async () => jsonResponse(sampleRequest, 201));
    const client = createApiClient({ baseUrl: BASE, getToken: () => "jwt-123", fetchImpl });

    const created = await client.createRequest(9, "คำร้องทั่วไป");

    expect(created.request_no).toBe("TH1-20261130-0001");
    const [url, init] = fetchImpl.mock.calls[0] as unknown as [string, RequestInit];
    expect(url).toBe(`${BASE}/requests`);
    expect(init.method).toBe("POST");
    expect(headerOf(init, "Authorization")).toBe("Bearer jwt-123");
    expect(headerOf(init, "Content-Type")).toBe("application/json");
    expect(JSON.parse(String(init.body))).toEqual({ submission_id: 9, service: "คำร้องทั่วไป" });
  });

  it("sends no Authorization header when there is no token", async () => {
    const login: LoginResponse = { token: "t", user: { id: 1, phone: "0812345678", name: "สมชาย", role: "citizen" } };
    const fetchImpl = vi.fn(async () => jsonResponse(login));
    const client = createApiClient({ baseUrl: BASE, getToken: () => null, fetchImpl });

    await client.login("0812345678");

    const [, init] = fetchImpl.mock.calls[0] as unknown as [string, RequestInit];
    expect(headerOf(init, "Authorization")).toBeUndefined();
    expect(JSON.parse(String(init.body))).toEqual({ phone: "0812345678" });
  });

  it("throws ApiError with code and message from a {code,message} body", async () => {
    const fetchImpl = vi.fn(async () => jsonResponse({ code: "invalid_phone", message: "เบอร์โทรไม่ถูกต้อง" }, 400));
    const client = createApiClient({ baseUrl: BASE, fetchImpl });

    const err = await client.login("123").catch((e: unknown) => e);

    expect(err).toBeInstanceOf(ApiError);
    expect(err).toMatchObject({ code: "invalid_phone", message: "เบอร์โทรไม่ถูกต้อง", status: 400 });
  });

  it("keeps the HTTP status when the error body is not JSON", async () => {
    const fetchImpl = vi.fn(async () => new Response("bad gateway", { status: 502, statusText: "Bad Gateway" }));
    const client = createApiClient({ baseUrl: BASE, fetchImpl });

    await expect(client.me()).rejects.toMatchObject({ code: "http_502", status: 502 });
  });

  it("wraps a network failure as ApiError network_error", async () => {
    const fetchImpl = vi.fn(async () => {
      throw new TypeError("Failed to fetch");
    });
    const client = createApiClient({ baseUrl: BASE, fetchImpl });

    await expect(client.health()).rejects.toMatchObject({ code: "network_error", status: 0 });
  });

  it("puts the token in the document URL for iframes", () => {
    const client = createApiClient({ baseUrl: BASE, getToken: () => "a b" });
    expect(client.documentUrl(12)).toBe(`${BASE}/submissions/12/document?token=a%20b`);
  });

  it("streams chat events with the token and session id", async () => {
    const body = 'event: token\ndata: {"text":"สวัสดี"}\n\nevent: done\ndata: {"session_id":"s9"}\n\n';
    const fetchImpl = vi.fn(async () => new Response(body, { headers: { "Content-Type": "text/event-stream" } }));
    const client = createApiClient({ baseUrl: BASE, getToken: () => "jwt", fetchImpl });
    const types: string[] = [];

    await client.chat("ทำบัตร", "s9", (e) => types.push(e.type));

    const [url, init] = fetchImpl.mock.calls[0] as unknown as [string, RequestInit];
    expect(url).toBe(`${BASE}/chat`);
    expect(headerOf(init, "Authorization")).toBe("Bearer jwt");
    expect(headerOf(init, "Accept")).toBe("text/event-stream");
    expect(JSON.parse(String(init.body))).toEqual({ message: "ทำบัตร", session_id: "s9" });
    expect(types).toEqual(["token", "done"]);
  });

  it("unwraps {items} list responses", async () => {
    const fetchImpl = vi.fn(async () => jsonResponse({ items: [sampleRequest] }));
    const client = createApiClient({ baseUrl: BASE, getToken: () => "staff", fetchImpl });

    const list = await client.adminListRequests("submitted");

    expect(list).toHaveLength(1);
    expect((fetchImpl.mock.calls[0] as unknown as [string])[0]).toBe(`${BASE}/admin/requests?status=submitted`);
  });
});

describe("alerts client", () => {
  it("lists alerts without a token and unwraps {items}", async () => {
    const alert = {
      id: 1, kind: "traffic", place: "อโศก", level: "high", message: "ตอนนี้อโศกรถติดนะ", camera_key: "asok",
      frame_url: "/api/v1/cctv/frames/asok", observed_at: "2026-11-30T06:00:00Z", created_at: "2026-11-30T06:00:01Z",
      read: false, public: false,
    };
    const fetchImpl = vi.fn(async () => jsonResponse({ items: [alert] }));
    const client = createApiClient({ baseUrl: BASE, getToken: () => null, fetchImpl });

    expect(await client.listAlerts()).toEqual([alert]);
    const [url, init] = fetchImpl.mock.calls[0] as unknown as [string, RequestInit];
    expect(url).toBe(`${BASE}/alerts`);
    expect(headerOf(init, "Authorization")).toBeUndefined();
  });

  it("subscribes to a place and surfaces a 404 when no camera is found", async () => {
    const fetchImpl = vi
      .fn()
      .mockResolvedValueOnce(jsonResponse({ id: 4, place: "อโศก", camera_key: "asok", created_at: "2026-11-30T06:00:00Z" }, 201))
      .mockResolvedValueOnce(jsonResponse({ code: "not_found", message: "ไม่พบกล้อง" }, 404));
    const client = createApiClient({ baseUrl: BASE, getToken: () => "jwt", fetchImpl });

    const sub = await client.subscribeAlerts("อโศก");
    expect(sub.camera_key).toBe("asok");
    const [url, init] = fetchImpl.mock.calls[0] as unknown as [string, RequestInit];
    expect(url).toBe(`${BASE}/alerts/subscriptions`);
    expect(JSON.parse(String(init.body))).toEqual({ place: "อโศก" });

    await expect(client.subscribeAlerts("ดาวอังคาร")).rejects.toMatchObject({ status: 404, code: "not_found" });
  });

  it("marks read and deletes a subscription, accepting empty bodies", async () => {
    const fetchImpl = vi
      .fn()
      .mockResolvedValueOnce(new Response("", { status: 200 }))
      .mockResolvedValueOnce(new Response(null, { status: 204 }));
    const client = createApiClient({ baseUrl: BASE, getToken: () => "jwt", fetchImpl });

    await expect(client.markAlertRead(7)).resolves.toBeUndefined();
    await expect(client.deleteAlertSubscription(4)).resolves.toBeUndefined();
    const calls = fetchImpl.mock.calls as unknown as [string, RequestInit][];
    expect(calls.map(([u, i]) => `${i.method} ${u}`)).toEqual([
      `POST ${BASE}/alerts/7/read`,
      `DELETE ${BASE}/alerts/subscriptions/4`,
    ]);
  });
});

describe("apiAssetUrl", () => {
  it("prefixes a relative frame_url with the API origin and adds a cache key", () => {
    expect(apiAssetUrl("/api/v1/cctv/frames/asok", undefined, BASE)).toBe("http://api.test/api/v1/cctv/frames/asok");
    expect(apiAssetUrl("/api/v1/cctv/frames/asok", "2026-11-30T06:00:00Z", BASE)).toBe(
      "http://api.test/api/v1/cctv/frames/asok?t=2026-11-30T06%3A00%3A00Z",
    );
  });

  it("keeps absolute URLs, and returns empty for an empty path", () => {
    expect(apiAssetUrl("https://cdn.test/f.jpg?x=1", "v", BASE)).toBe("https://cdn.test/f.jpg?x=1&t=v");
    expect(apiAssetUrl("", "v", BASE)).toBe("");
  });
});
