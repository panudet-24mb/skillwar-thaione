/**
 * ThaiOne API client (binding contract: contracts/openapi.yaml, base /api/v1).
 * Errors from the API are JSON `{code, message}` and are thrown as ApiError.
 */
import {
  consumeChatStream,
  type ApiErrorBody,
  type ChatEvent,
  type ChatSource,
  type CctvObservation,
} from "./sse";

export type {
  ChatEvent,
  ChatSource,
  CctvObservation,
  CctvCamera,
  CctvAssessment,
  FloodStation,
  FormDraft,
  TraceEvent,
  TraceStep,
} from "./sse";

export const API_BASE = (
  process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080/api/v1"
).replace(/\/+$/, "");

/** Origin of the API host ("" when API_BASE is a same-origin relative path). */
function originOf(base: string): string {
  try {
    return new URL(base).origin;
  } catch {
    return "";
  }
}

/**
 * Makes an API-relative asset path (for example a CCTV frame_url
 * "/api/v1/cctv/frames/asok") absolute against the API host origin.
 * `version` (such as captured_at) is appended so a newer frame is not served from cache.
 */
export function apiAssetUrl(path: string, version?: string, base: string = API_BASE): string {
  if (!path) return "";
  const url = /^https?:\/\//i.test(path) ? path : `${originOf(base)}${path.startsWith("/") ? "" : "/"}${path}`;
  if (!version) return url;
  return `${url}${url.includes("?") ? "&" : "?"}t=${encodeURIComponent(version)}`;
}

export type AlertKind = "traffic" | "flood";
export interface Alert {
  id: number | string;
  kind: AlertKind | string;
  place: string;
  level: string;
  message: string;
  camera_key?: string | null;
  frame_url?: string | null;
  observed_at?: string | null;
  created_at: string;
  read: boolean;
  public: boolean;
}
export interface AlertSubscription {
  id: number | string;
  place: string;
  camera_key?: string | null;
  created_at: string;
}

export type Role = "citizen" | "staff";
export interface User {
  id: number | string;
  phone: string;
  name: string;
  name_en?: string;
  role: Role;
  /** Last digits only, e.g. x-xxxx-xxxxx-56-3; the full number never reaches the browser. */
  national_id_masked?: string;
}
export interface LoginResponse {
  token: string;
  user: User;
}
export interface IdCardLoginResponse extends LoginResponse {
  /** true when this confirmation registered a new account. */
  created: boolean;
}
/** What was read from the card, for the person to check before signing in. */
export interface IdCardScan {
  /** Sealed by the server; send it back to confirm (valid 5 minutes). */
  scan_token: string;
  /** true when an account already exists for this card. */
  existing: boolean;
  card: { card_no: string; full_name: string; full_name_en: string };
}

export interface FormField {
  key: string;
  label: string;
  type: string;
  required: boolean;
}
export interface FormTemplate {
  id: number | string;
  code: string;
  title: string;
  agency: string;
  source_url: string;
  /** Document category, e.g. "มอบอำนาจ" or "คำร้อง". */
  category?: string;
  fields: FormField[];
}
export interface Submission {
  id: number | string;
  template_id: number | string;
  template_title: string;
  template_code?: string;
  /** Document category, e.g. "มอบอำนาจ" or "คำร้อง". */
  template_category?: string;
  data: Record<string, string>;
  created_at: string;
}
/** One past conversation in GET /chat/sessions. */
export interface ChatSession {
  session_id: string;
  /** The first question asked in the conversation. */
  title: string;
  message_count: number;
  started_at: string;
  last_at: string;
}

export const REQUEST_STATUSES = [
  "submitted",
  "in_review",
  "approved",
  "rejected",
  "completed",
] as const;
export type RequestStatus = (typeof REQUEST_STATUSES)[number];

export interface RequestHistoryEntry {
  id?: number | string;
  from_status?: RequestStatus | null;
  to_status: RequestStatus;
  changed_by?: number | string | null;
  note?: string | null;
  changed_at: string;
}
export interface ServiceRequest {
  id: number | string;
  request_no: string;
  service: string;
  status: RequestStatus;
  created_at: string;
  updated_at: string;
  submission_id?: number | string;
  user_name?: string;
  user_phone?: string;
  history?: RequestHistoryEntry[];
}

export interface ChatHistoryItem {
  role: "user" | "assistant";
  content: string;
  sources?: ChatSource[] | null;
  created_at?: string;
}

/* ---------- kiosk (research/kiosk/kiosk-steps.md Phase 1-2) ---------- */

export interface HandbookItem {
  id: string;
  title: string;
  agency: string;
  ministry: string;
  category: string;
  procedure_type: string;
  days: number;
  fee: number;
  doc_count: number;
  criteria: string;
  updated_at: string | null;
  score?: number;
}

export const JOURNEY_STEPS = ["consent", "documents", "form", "review", "done"] as const;
export type JourneyStep = (typeof JOURNEY_STEPS)[number];
export type JourneyStatus = "active" | "paused" | "submitted" | "abandoned" | "expired";
export type InputMode = "" | "touch" | "voice" | "keypad" | "volunteer";
export type UsageEvent = "visit" | "search" | "view_service" | "print" | "help" | "talk" | "start_task" | "reset";
export type JourneyClientEvent =
  | "help_requested" | "assisted" | "printed" | "read_aloud" | "language_changed" | "text_size_changed" | "timeout_warning";

export interface Journey {
  id: number;
  ref_code: string;
  service: string;
  handbook_id: string;
  template_id: number;
  template_title: string;
  step: JourneyStep;
  status: JourneyStatus;
  filled_keys: string[];
  submission_id: number | null;
  request_id: number | null;
  request_no?: string;
  started_kiosk: string;
  last_kiosk: string;
  consent_at: string | null;
  expires_at: string;
  created_at: string;
  updated_at: string;
  data?: Record<string, string>;
  missing_fields?: string[];
}

/** Where and how the person acted; sent with every journey call. */
export interface KioskMeta {
  kiosk: string;
  input_mode?: InputMode;
}

export class ApiError extends Error {
  readonly code: string;
  readonly status: number;
  /** form field the error is about, when the API names one */
  readonly field?: string;
  constructor(status: number, body: ApiErrorBody & { field?: string }) {
    super(body.message);
    this.name = "ApiError";
    this.code = body.code;
    this.status = status;
    this.field = body.field;
  }
}

export interface ApiClientOptions {
  baseUrl?: string;
  getToken?: () => string | null;
  fetchImpl?: typeof fetch;
}

interface RequestOptions {
  method?: "GET" | "POST" | "PATCH" | "DELETE";
  body?: unknown;
  signal?: AbortSignal;
  accept?: string;
}

/** Reads an error response into ApiError, tolerating non-JSON bodies. */
async function toApiError(res: Response): Promise<ApiError> {
  let body: ApiErrorBody & { field?: string } = { code: `http_${res.status}`, message: res.statusText || "เกิดข้อผิดพลาด" };
  try {
    const parsed: unknown = await res.json();
    if (parsed && typeof parsed === "object" && "code" in parsed && "message" in parsed) {
      const p = parsed as ApiErrorBody & { field?: unknown };
      body = { code: String(p.code), message: String(p.message), ...(typeof p.field === "string" ? { field: p.field } : {}) };
    }
  } catch {
    /* body was not JSON: keep the HTTP status as the error */
  }
  return new ApiError(res.status, body);
}

/** Network failure (API down, CORS) becomes an ApiError so callers handle one type. */
function networkError(err: unknown): ApiError {
  const message = err instanceof Error ? err.message : String(err);
  return new ApiError(0, {
    code: "network_error",
    message: `ติดต่อเซิร์ฟเวอร์ไม่ได้ (${message})`,
  });
}

export function createApiClient(options: ApiClientOptions = {}) {
  const baseUrl = (options.baseUrl ?? API_BASE).replace(/\/+$/, "");
  const getToken = options.getToken ?? (() => null);
  const doFetch: typeof fetch = (...args) => (options.fetchImpl ?? fetch)(...args);

  async function send(path: string, opts: RequestOptions = {}): Promise<Response> {
    const headers: Record<string, string> = { Accept: opts.accept ?? "application/json" };
    const token = getToken();
    if (token) headers.Authorization = `Bearer ${token}`;
    if (opts.body !== undefined) headers["Content-Type"] = "application/json";
    let res: Response;
    try {
      res = await doFetch(`${baseUrl}${path}`, {
        method: opts.method ?? "GET",
        headers,
        body: opts.body === undefined ? undefined : JSON.stringify(opts.body),
        signal: opts.signal,
      });
    } catch (err) {
      if (err instanceof DOMException && err.name === "AbortError") throw err;
      throw networkError(err);
    }
    if (!res.ok) throw await toApiError(res);
    return res;
  }

  async function json<T>(path: string, opts?: RequestOptions): Promise<T> {
    const res = await send(path, opts);
    if (res.status === 204) return undefined as T;
    const text = await res.text();
    if (!text) return undefined as T; // e.g. POST /alerts/{id}/read answering 200 with no body
    return JSON.parse(text) as T;
  }

  const items = <T>(v: { items?: T[] } | T[] | null | undefined): T[] =>
    Array.isArray(v) ? v : (v?.items ?? []);

  return {
    baseUrl,
    request: json,
    health: () => json<Record<string, unknown>>("/health"),
    login: (phone: string, name?: string) =>
      json<LoginResponse>("/auth/login", { method: "POST", body: name ? { phone, name } : { phone } }),
    me: () => json<User>("/me"),

    /** POST /auth/id-card/confirm: the person confirmed the card is theirs; registers or signs in. */
    confirmIdCard: (scanToken: string) =>
      json<IdCardLoginResponse>("/auth/id-card/confirm", { method: "POST", body: { scan_token: scanToken } }),

    /** POST /auth/id-card: read 1 to 3 photos of the same ID card. Does not sign in. */
    async scanIdCard(images: Blob[], signal?: AbortSignal): Promise<IdCardScan> {
      const form = new FormData();
      images.forEach((img, i) => form.append("file", img, `card-${i + 1}.jpg`));
      const headers: Record<string, string> = { Accept: "application/json" };
      let res: Response;
      try {
        res = await doFetch(`${baseUrl}/auth/id-card`, { method: "POST", headers, body: form, signal });
      } catch (err) {
        if (err instanceof DOMException && err.name === "AbortError") throw err;
        throw networkError(err);
      }
      if (!res.ok) throw await toApiError(res);
      return (await res.json()) as IdCardScan;
    },

    /** POST /chat and stream the SSE events back through onEvent. */
    async chat(
      message: string,
      sessionId: string | null,
      onEvent: (event: ChatEvent) => void,
      signal?: AbortSignal,
    ): Promise<void> {
      const body = sessionId ? { message, session_id: sessionId } : { message };
      const res = await send("/chat", { method: "POST", body, signal, accept: "text/event-stream" });
      if (!res.body) throw new ApiError(res.status, { code: "empty_stream", message: "ไม่ได้รับข้อมูลจากผู้ช่วย" });
      await consumeChatStream(res.body, onEvent);
    },
    chatSessions: async () => items(await json<{ items?: ChatSession[] } | ChatSession[]>("/chat/sessions")),
    chatHistory: async (sessionId: string) =>
      items(await json<{ items?: ChatHistoryItem[] } | ChatHistoryItem[]>(
        `/chat/history?session_id=${encodeURIComponent(sessionId)}`,
      )),
    latestCctv: async () =>
      items(await json<{ items?: CctvObservation[] }>("/cctv/observations/latest")),

    /** Alerts for me (when logged in) plus public alerts such as flood warnings. */
    listAlerts: async (signal?: AbortSignal) =>
      items(await json<{ items?: Alert[] } | Alert[]>("/alerts", { signal })),
    markAlertRead: (id: number | string) =>
      json<unknown>(`/alerts/${encodeURIComponent(String(id))}/read`, { method: "POST" }),
    /** Follow a place; the API answers 404 when it has no camera for it. */
    subscribeAlerts: (place: string) =>
      json<AlertSubscription>("/alerts/subscriptions", { method: "POST", body: { place } }),
    listAlertSubscriptions: async () =>
      items(await json<{ items?: AlertSubscription[] } | AlertSubscription[]>("/alerts/subscriptions")),
    deleteAlertSubscription: (id: number | string) =>
      json<unknown>(`/alerts/subscriptions/${encodeURIComponent(String(id))}`, { method: "DELETE" }),

    listForms: async () => items(await json<{ items?: FormTemplate[] } | FormTemplate[]>("/forms")),
    getForm: (id: number | string) => json<FormTemplate>(`/forms/${encodeURIComponent(String(id))}`),

    createSubmission: (templateId: number | string, data: Record<string, string>) =>
      json<Submission>("/submissions", { method: "POST", body: { template_id: templateId, data } }),
    listSubmissions: async () => items(await json<{ items?: Submission[] } | Submission[]>("/submissions")),
    getSubmission: (id: number | string) => json<Submission>(`/submissions/${encodeURIComponent(String(id))}`),
    /** Printable HTML; the token goes in the query because iframes cannot send headers. */
    documentUrl: (id: number | string) => {
      const token = getToken();
      const q = token ? `?token=${encodeURIComponent(token)}` : "";
      return `${baseUrl}/submissions/${encodeURIComponent(String(id))}/document${q}`;
    },

    createRequest: (submissionId: number | string, service: string) =>
      json<ServiceRequest>("/requests", { method: "POST", body: { submission_id: submissionId, service } }),
    listRequests: async () => items(await json<{ items?: ServiceRequest[] } | ServiceRequest[]>("/requests")),
    getRequest: (id: number | string) => json<ServiceRequest>(`/requests/${encodeURIComponent(String(id))}`),

    /* kiosk: public */
    searchHandbook: async (q: string, limit = 5, signal?: AbortSignal) =>
      items(await json<{ items?: HandbookItem[] }>(
        `/handbook/search?q=${encodeURIComponent(q)}&limit=${limit}`, { signal },
      )),
    getHandbook: (id: string) => json<HandbookItem>(`/handbook/${encodeURIComponent(id)}`),
    /** Anonymous count only; never send what the person typed or said. */
    kioskUsage: (kiosk: string, event: UsageEvent, category = "") =>
      json<void>("/kiosk/usage", { method: "POST", body: { kiosk, event, category } }),

    /* kiosk: signed-in journeys */
    listJourneys: async () => items(await json<{ items?: Journey[] }>("/kiosk/journeys")),
    getJourney: (id: number) => json<Journey>(`/kiosk/journeys/${id}`),
    createJourney: (meta: KioskMeta, templateId: number, service: string, handbookId = "") =>
      json<Journey>("/kiosk/journeys", {
        method: "POST",
        body: { ...meta, template_id: templateId, service, handbook_id: handbookId },
      }),
    updateJourney: (
      id: number,
      meta: KioskMeta,
      change: { step?: JourneyStep; status?: "paused" | "active"; data?: Record<string, string> },
    ) => json<Journey>(`/kiosk/journeys/${id}`, { method: "PATCH", body: { ...meta, ...change } }),
    consentJourney: (id: number, meta: KioskMeta, method: "touch" | "voice" | "sign" | "volunteer_read") =>
      json<Journey>(`/kiosk/journeys/${id}/consent`, { method: "POST", body: { ...meta, method } }),
    journeyEvent: (id: number, meta: KioskMeta, event: JourneyClientEvent) =>
      json<void>(`/kiosk/journeys/${id}/events`, { method: "POST", body: { ...meta, event } }),
    submitJourney: (id: number, meta: KioskMeta) =>
      json<Journey>(`/kiosk/journeys/${id}/submit`, { method: "POST", body: meta }),
    discardJourney: (id: number, meta: KioskMeta) =>
      json<Journey>(`/kiosk/journeys/${id}/discard`, { method: "POST", body: meta }),

    adminListRequests: async (status?: RequestStatus | "") =>
      items(await json<{ items?: ServiceRequest[] } | ServiceRequest[]>(
        status ? `/admin/requests?status=${encodeURIComponent(status)}` : "/admin/requests",
      )),
    adminUpdateStatus: (id: number | string, status: RequestStatus, note?: string) =>
      json<ServiceRequest>(`/admin/requests/${encodeURIComponent(String(id))}/status`, {
        method: "PATCH",
        body: note ? { status, note } : { status },
      }),
  };
}

export type ApiClient = ReturnType<typeof createApiClient>;

/* ---------- browser session (token kept in localStorage) ---------- */

const TOKEN_KEY = "thaione.token";
const USER_KEY = "thaione.user";
export const AUTH_EVENT = "thaione:auth";
/** Fired after a new subscription so the alerts bell refreshes without waiting for its next poll. */
export const ALERTS_REFRESH_EVENT = "thaione:alerts-refresh";

function storage(): Storage | null {
  try {
    return typeof window === "undefined" ? null : window.localStorage;
  } catch {
    return null;
  }
}

export function getToken(): string | null {
  return storage()?.getItem(TOKEN_KEY) ?? null;
}

export function getStoredUserRaw(): string | null {
  return storage()?.getItem(USER_KEY) ?? null;
}

export function saveSession(session: LoginResponse): void {
  const s = storage();
  if (!s) return;
  s.setItem(TOKEN_KEY, session.token);
  s.setItem(USER_KEY, JSON.stringify(session.user));
  window.dispatchEvent(new Event(AUTH_EVENT));
}

export function clearSession(): void {
  const s = storage();
  if (!s) return;
  s.removeItem(TOKEN_KEY);
  s.removeItem(USER_KEY);
  window.dispatchEvent(new Event(AUTH_EVENT));
}

/** Default client for the app: reads the token from localStorage on every call. */
export const api = createApiClient({ getToken });

/** Thai message for any thrown value, used by pages to show errors. */
export function errorMessage(err: unknown): string {
  if (err instanceof ApiError) {
    if (err.status === 401) return "กรุณาเข้าสู่ระบบก่อน";
    return err.message;
  }
  return err instanceof Error ? err.message : "เกิดข้อผิดพลาด";
}
