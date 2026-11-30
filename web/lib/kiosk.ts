/**
 * Kiosk settings, wording and helpers (research/kiosk/kiosk-steps.md Phase 1-2).
 * Spec codes in comments (H#, S#, V#) point to research/kiosk/kiosk-systems.md section 3.
 */
import type { HandbookItem } from "./api";

/** Which kiosk this screen is. A main kiosk has a volunteer on site; a secondary one uses a video call (V1, V2). */
export const KIOSK_CODE = process.env.NEXT_PUBLIC_KIOSK_CODE || "K-DEMO-01";
export const KIOSK_KIND: "main" | "secondary" =
  process.env.NEXT_PUBLIC_KIOSK_KIND === "secondary" ? "secondary" : "main";

/** Idle rules (S5): ask after 60 s, give 20 s to answer, then clear everything. */
export const IDLE_ASK_MS = 60_000;
export const IDLE_ANSWER_S = 20;

export type Lang = "th" | "en";
export const SPEECH_LANG: Record<Lang, string> = { th: "th-TH", en: "en-US" };
export type TextSize = 0 | 1 | 2;

const TH = {
  appName: "ตู้ ThaiOne",
  demo: "ระบบสาธิต ยังไม่ใช่บริการทางราชการ",
  greetHome: "สวัสดีค่ะ น้องวันช่วยหาข้อมูลบริการรัฐ หรือพาทำเรื่องได้ เลือกปุ่มด้านล่าง หรือกดปุ่มไมค์แล้วพูดได้เลยค่ะ",
  homeTitle: "วันนี้ให้น้องวันช่วยเรื่องอะไรคะ",
  homeSub: "แตะปุ่มใหญ่ หรือพูดกับน้องวัน ไม่ต้องเสียบบัตรถ้าแค่หาข้อมูล",
  search: "ค้นหาข้อมูลบริการ",
  searchSub: "ต้องใช้เอกสารอะไร ไปที่ไหน เสียเงินเท่าไร",
  talk: "คุยกับน้องวัน",
  talkSub: "พูดหรือพิมพ์ถาม น้องวันตอบเป็นเสียง",
  task: "ทำเรื่องที่ต้องใช้บัตร",
  taskSub: "ยื่นคำร้อง มอบอำนาจ หรือทำเรื่องที่ค้างไว้ต่อ",
  help: "เรียกเจ้าหน้าที่",
  back: "ย้อนกลับ",
  home: "หน้าแรก",
  readAloud: "อ่านออกเสียง",
  stopReading: "หยุดอ่าน",
  textSize: "ขนาดตัวอักษร",
  sizes: ["ปกติ", "ใหญ่", "ใหญ่มาก"],
  contrast: "สีเข้ม อ่านง่าย",
  language: "English",
  voiceOn: "เสียงตอบ เปิด",
  voiceOff: "เสียงตอบ ปิด",
  voiceToggleOff: "ปิดเสียงตอบ",
  voiceToggleOn: "เปิดเสียงตอบ",
  searchTitle: "ค้นหาข้อมูลบริการ",
  searchHint: "พิมพ์หรือพูดชื่อเรื่อง เช่น บัตรประชาชนหาย",
  searchButton: "ค้นหา",
  popular: "เรื่องที่คนถามบ่อย",
  results: (n: number) => `พบ ${n} เรื่องที่ใกล้เคียง`,
  noResults: "ยังไม่พบเรื่องที่ตรง ลองใช้คำอื่น ถามน้องวัน หรือเรียกเจ้าหน้าที่",
  searching: "กำลังค้นหา…",
  sayService: (n: number) => `พบ ${n} เรื่อง แตะเรื่องที่ต้องการเพื่อดูรายละเอียดค่ะ`,
  fee: "ค่าธรรมเนียม",
  free: "ไม่เสียค่าธรรมเนียม",
  baht: (n: number) => `${n.toLocaleString("th-TH")} บาท`,
  days: "ระยะเวลา",
  dayCount: (n: number) => (n > 0 ? `ประมาณ ${n.toLocaleString("th-TH")} วัน` : "ไม่ระบุ"),
  docs: "เอกสาร",
  docCount: (n: number) => (n > 0 ? `${n} รายการ` : "ไม่ระบุ"),
  agency: "หน่วยงาน",
  criteria: "เงื่อนไขและหลักเกณฑ์",
  showMore: "อ่านต่อ",
  showLess: "ย่อ",
  source: "ที่มา: คู่มือสำหรับประชาชน (สำนักงาน ก.พ.ร.)",
  updated: "ปรับปรุงเมื่อ",
  print: "พิมพ์ใบสรุป",
  qrTitle: "สแกนเพื่อดูต่อในมือถือ",
  askAbout: "ถามน้องวันเรื่องนี้",
  doHere: "ทำเรื่องนี้ที่ตู้",
  talkTitle: "คุยกับน้องวัน",
  talkSubLong: "กดปุ่มไมค์แล้วพูดภาษาไทย หรือพิมพ์ถามด้านล่าง",
  micStart: "กดแล้วพูด",
  micStop: "หยุดฟัง",
  typeHere: "หรือพิมพ์ถามตรงนี้",
  send: "ส่งข้อความ",
  heard: "ได้ยินว่า",
  replyHere: "คำตอบของน้องวันจะแสดงที่นี่",
  noMic: "ตู้นี้ฟังเสียงไม่ได้ พิมพ์ข้อความแทนได้",
  stateIdle: "น้องวันพร้อมช่วย",
  stateListen: "น้องวันกำลังฟัง…",
  stateThink: "น้องวันกำลังคิด…",
  stateTalk: "น้องวันกำลังพูด…",
  idleTitle: "ยังใช้ตู้อยู่ไหมคะ",
  idleBody: (s: number) => `ถ้าไม่แตะหน้าจอ ตู้จะล้างข้อมูลและกลับหน้าแรกใน ${s} วินาที`,
  idleStay: "ยังใช้อยู่",
  idleEnd: "จบการใช้งาน",
  helpTitleMain: "แจ้งเจ้าหน้าที่แล้ว",
  helpBodyMain: "เจ้าหน้าที่หรืออาสาประจำตู้กำลังมาช่วย กรุณารอที่ตู้สักครู่",
  helpTitleSecondary: "กำลังต่อสายเจ้าหน้าที่",
  helpBodySecondary: "ระบบวิดีโอคอลและล่ามภาษามือ (TTRS) ยังไม่เปิดในตู้สาธิต ระหว่างนี้โทรสายด่วนศูนย์บริการประชาชน 1111 ได้",
  close: "ปิด",
  // tasks
  loginTitle: "ยืนยันตัวตนก่อนทำเรื่อง",
  loginBody: "เรื่องที่ต้องใช้ชื่อ เลขบัตร หรือเบอร์โทร ต้องยืนยันตัวตนก่อน ระบบจะจำว่าคุณทำถึงขั้นไหน กลับมาทำต่อที่ตู้ไหนก็ได้",
  loginCard: "เสียบบัตรประชาชน",
  loginCardSoon: "เครื่องอ่านบัตรจะเปิดใช้เร็ว ๆ นี้",
  loginPhone: "ยืนยันด้วยเบอร์โทร",
  tasksTitle: "เรื่องของฉัน",
  tasksOpen: "เรื่องที่ทำค้างไว้",
  tasksNone: "ยังไม่มีเรื่องที่ค้างอยู่",
  tasksNew: "เริ่มเรื่องใหม่",
  resume: "ทำต่อ",
  stepOf: (n: number, total: number) => `ขั้นที่ ${n} จาก ${total}`,
  stepNames: ["ยินยอม", "เตรียมเอกสาร", "กรอกข้อมูล", "ตรวจทาน", "เสร็จ"],
  statusNames: { active: "กำลังทำ", paused: "พักไว้", submitted: "ยื่นแล้ว", abandoned: "ยกเลิก", expired: "หมดอายุ" },
  savedAt: "บันทึกล่าสุด",
  ref: "รหัสอ้างอิง",
  chooseTitle: "เลือกเรื่องที่จะทำ",
  forService: "เรื่อง",
  petition: "ยื่นคำร้องทั่วไป",
  petitionSub: "เขียนคำร้องถึงหน่วยงาน พิมพ์ไปยื่นหรือส่งให้เจ้าหน้าที่",
  poa: "หนังสือมอบอำนาจ",
  poaSub: "ให้ญาติหรือผู้ดูแลไปทำเรื่องแทน เหมาะกับผู้ป่วยติดเตียงหรือผู้ที่เดินทางไม่ได้",
  consentTitle: "ขอความยินยอมเก็บข้อมูล",
  consentBody: [
    "ตู้จะเก็บข้อมูลที่คุณกรอก เช่น ชื่อ เลขบัตร ที่อยู่ เบอร์โทร เพื่อทำเรื่องนี้และให้คุณกลับมาทำต่อได้",
    "ข้อมูลถูกเข้ารหัส เรื่องที่ทำไม่เสร็จจะลบข้อมูลที่กรอกภายใน 90 วัน",
    "ตู้บันทึกขั้นตอนที่ทำ (ขั้นไหน เมื่อไร ตู้ไหน) แต่ไม่บันทึกเสียงหรือรูปหน้า",
    "คุณยกเลิกและลบเรื่องนี้ได้ทุกเมื่อ",
  ],
  consentYes: "ยินยอม ทำต่อ",
  consentNo: "ไม่ยินยอม กลับ",
  docsTitle: "เตรียมเอกสารให้พร้อม",
  docsSub: "แตะเพื่อติ๊กว่ามีแล้ว ไม่มีครบก็ทำต่อได้ ระบบจะพิมพ์รายการให้",
  docsFromHandbook: (n: number) => `คู่มือประชาชนระบุเอกสาร ${n} รายการ ให้ถามเจ้าหน้าที่ถ้าไม่แน่ใจ`,
  formTitle: "กรอกข้อมูล",
  formSub: "ระบบบันทึกทุกช่องที่กรอกทันที ออกไปแล้วกลับมาทำต่อได้",
  required: "จำเป็น",
  saving: "กำลังบันทึก…",
  saved: "บันทึกแล้ว",
  next: "ถัดไป",
  reviewTitle: "ตรวจทานก่อนส่ง",
  reviewSub: "ฟังหรืออ่านทวนให้ครบ ถ้าผิดแตะแก้ไขได้",
  edit: "แก้ไข",
  missing: "ยังไม่ได้กรอก",
  submit: "ยืนยันส่งเรื่อง",
  submitting: "กำลังส่ง…",
  doneTitle: "ส่งเรื่องเรียบร้อย",
  doneBody: "เก็บใบสรุปไว้ ใช้เลขคำขอนี้ติดตามสถานะ",
  requestNo: "เลขคำขอ",
  finish: "เสร็จแล้ว ออกจากระบบ",
  pause: "พักไว้ก่อน",
  pausedTitle: "พักเรื่องไว้แล้ว",
  pausedBody: "เสียบบัตรหรือยืนยันเบอร์โทรที่ตู้ไหนก็ได้ แล้วกลับมาทำต่อจากขั้นเดิม",
  discard: "ยกเลิกและลบเรื่องนี้",
  discardConfirm: "ยืนยันลบ",
  slipNote: "ใบสรุปนี้ไม่ใช่เอกสารราชการ",
  slipKiosk: "ตู้",
  slipDate: "วันที่",
  slipNext: "สิ่งที่ต้องทำต่อ",
  logout: "ออกจากระบบ",
  signedInAs: "ยืนยันตัวตนแล้ว",
  contentThaiOnly: "",
};

type Text = typeof TH;

const EN: Text = {
  ...TH,
  appName: "ThaiOne kiosk",
  demo: "Demo system, not an official government service",
  greetHome: "Hello, I am Nong One. I can find government service information or guide you through a request. Choose a button below or press the mic and speak.",
  homeTitle: "How can Nong One help you today?",
  homeSub: "Tap a big button or talk to Nong One. No card needed to look up information.",
  search: "Find service information",
  searchSub: "Documents, where to go, fees",
  talk: "Talk to Nong One",
  talkSub: "Speak or type; Nong One answers aloud",
  task: "Do a request (ID needed)",
  taskSub: "File a petition, give power of attorney, or continue a saved request",
  help: "Call staff",
  back: "Back",
  home: "Home",
  readAloud: "Read aloud",
  stopReading: "Stop",
  textSize: "Text size",
  sizes: ["Normal", "Large", "Extra large"],
  contrast: "High contrast",
  language: "ภาษาไทย",
  voiceOn: "Voice on",
  voiceOff: "Voice off",
  voiceToggleOff: "Turn voice replies off",
  voiceToggleOn: "Turn voice replies on",
  searchTitle: "Find service information",
  searchHint: "Type or say a topic, e.g. lost ID card",
  searchButton: "Search",
  popular: "Popular topics",
  results: (n) => `${n} matching services`,
  noResults: "Nothing matched. Try other words, ask Nong One, or call staff.",
  searching: "Searching…",
  sayService: (n) => `Found ${n} services. Tap one to see details.`,
  fee: "Fee",
  free: "No fee",
  baht: (n) => `${n.toLocaleString("en-US")} baht`,
  days: "Time",
  dayCount: (n) => (n > 0 ? `About ${n} days` : "Not stated"),
  docs: "Documents",
  docCount: (n) => (n > 0 ? `${n} items` : "Not stated"),
  agency: "Agency",
  criteria: "Rules and conditions",
  showMore: "Read more",
  showLess: "Show less",
  source: "Source: Citizen handbook (OPDC), in Thai",
  updated: "Updated",
  print: "Print summary",
  qrTitle: "Scan to continue on your phone",
  askAbout: "Ask Nong One about this",
  doHere: "Do this at the kiosk",
  talkTitle: "Talk to Nong One",
  talkSubLong: "Press the mic and speak, or type below. Answers are in Thai for now.",
  micStart: "Press and speak",
  micStop: "Stop listening",
  typeHere: "Or type your question here",
  send: "Send",
  heard: "Heard",
  replyHere: "Nong One's answer appears here",
  noMic: "This kiosk cannot listen. Type instead.",
  stateIdle: "Nong One is ready",
  stateListen: "Listening…",
  stateThink: "Thinking…",
  stateTalk: "Speaking…",
  idleTitle: "Are you still there?",
  idleBody: (s) => `If you do not touch the screen, the kiosk clears your data and returns home in ${s} seconds.`,
  idleStay: "I am still here",
  idleEnd: "End session",
  helpTitleMain: "Staff has been called",
  helpBodyMain: "A volunteer or staff member is on the way. Please wait at the kiosk.",
  helpTitleSecondary: "Calling staff",
  helpBodySecondary: "Video calls and sign-language interpreting (TTRS) are not on in this demo kiosk. Call the government hotline 1111 meanwhile.",
  close: "Close",
  loginTitle: "Verify yourself first",
  loginBody: "Requests that use your name, ID number or phone need verification. The kiosk remembers your step so you can continue at any kiosk.",
  loginCard: "Insert ID card",
  loginCardSoon: "Card reader coming soon",
  loginPhone: "Verify with phone number",
  tasksTitle: "My requests",
  tasksOpen: "Saved requests",
  tasksNone: "No saved requests",
  tasksNew: "Start a new request",
  resume: "Continue",
  stepOf: (n, total) => `Step ${n} of ${total}`,
  stepNames: ["Consent", "Documents", "Fill in", "Review", "Done"],
  statusNames: { active: "In progress", paused: "Paused", submitted: "Submitted", abandoned: "Cancelled", expired: "Expired" },
  savedAt: "Last saved",
  ref: "Reference",
  chooseTitle: "Choose what to do",
  forService: "Topic",
  petition: "General petition",
  petitionSub: "Write a petition to an agency; print it or send it to staff",
  poa: "Power of attorney",
  poaSub: "Let a relative or carer act for you, e.g. if you are bedridden or cannot travel",
  consentTitle: "Consent to keep your data",
  consentBody: [
    "The kiosk keeps what you enter, such as name, ID number, address and phone, to do this request and let you continue later.",
    "Data is encrypted. Unfinished requests have their entered data deleted within 90 days.",
    "The kiosk logs the steps you take (which step, when, which kiosk) but never records your voice or face.",
    "You can cancel and delete this request at any time.",
  ],
  consentYes: "I agree, continue",
  consentNo: "I do not agree, go back",
  docsTitle: "Get your documents ready",
  docsSub: "Tap to tick what you have. You can continue without all of them; the list is printed for you.",
  docsFromHandbook: (n) => `The handbook lists ${n} documents. Ask staff if unsure.`,
  formTitle: "Fill in the form",
  formSub: "Every field is saved as you go. You can leave and continue later.",
  required: "required",
  saving: "Saving…",
  saved: "Saved",
  next: "Next",
  reviewTitle: "Check before sending",
  reviewSub: "Listen or read it through. Tap Edit to fix anything.",
  edit: "Edit",
  missing: "Not filled in",
  submit: "Send request",
  submitting: "Sending…",
  doneTitle: "Request sent",
  doneBody: "Keep the summary. Use this request number to follow the status.",
  requestNo: "Request number",
  finish: "Done, sign out",
  pause: "Save for later",
  pausedTitle: "Saved for later",
  pausedBody: "Insert your card or verify your phone at any kiosk to continue from the same step.",
  discard: "Cancel and delete this request",
  discardConfirm: "Yes, delete",
  slipNote: "This summary is not an official document",
  slipKiosk: "Kiosk",
  slipDate: "Date",
  slipNext: "What to do next",
  logout: "Sign out",
  signedInAs: "Verified",
  contentThaiOnly: "Service details are in Thai.",
};

export const TEXT: Record<Lang, Text> = { th: TH, en: EN };

/** Shows only the last 3 digits of a national ID (kiosk-steps.md 2.4): x-xxxx-xxxxx-12-3. */
export function maskIdCard(v: string): string {
  const d = v.replace(/\D/g, "");
  if (d.length !== 13) return v ? "•••" : "";
  return `x-xxxx-xxxxx-${d.slice(10, 12)}-${d[12]}`;
}

/** Documents to prepare per form template code (kiosk-steps.md Phase 2, step "documents"). */
export const TEMPLATE_DOCS: Record<string, { th: string; en: string }[]> = {
  general_petition: [
    { th: "บัตรประจำตัวประชาชน", en: "National ID card" },
    { th: "เอกสารที่เกี่ยวกับเรื่องที่ร้อง (ถ้ามี)", en: "Documents about your request (if any)" },
    { th: "เบอร์โทรที่ติดต่อได้", en: "A phone number we can reach" },
  ],
  power_of_attorney: [
    { th: "บัตรประชาชนของผู้มอบอำนาจ", en: "ID card of the person giving authority" },
    { th: "บัตรประชาชนของผู้รับมอบอำนาจ", en: "ID card of the person receiving authority" },
    { th: "สำเนาทะเบียนบ้านของทั้งสองคน (ถ้าหน่วยงานขอ)", en: "House registration of both (if the agency asks)" },
    { th: "อากรแสตมป์ (บางหน่วยงานต้องใช้)", en: "Duty stamp (some agencies require it)" },
  ],
};

/** Text read aloud for a service card (S6). */
export function serviceSpeech(item: HandbookItem, lang: Lang): string {
  const t = TEXT[lang];
  const fee = item.fee > 0 ? t.baht(item.fee) : t.free;
  return [item.title, `${t.agency} ${item.agency}`, `${t.fee} ${fee}`, `${t.days} ${t.dayCount(item.days)}`,
    `${t.docs} ${t.docCount(item.doc_count)}`].join(". ");
}

/* The kiosk sends people to /login?next=/avatar to verify (the card reader will live there);
 * this keeps the service they picked so the kiosk opens it again when they come back. */
const PENDING_KEY = "thaione.kiosk.pendingTask";
export interface PendingTask {
  service?: { title: string; handbookId: string };
}
export function savePendingTask(task: PendingTask): void {
  try {
    sessionStorage.setItem(PENDING_KEY, JSON.stringify(task));
  } catch {
    /* blocked storage: the person picks the service again */
  }
}
export function takePendingTask(): PendingTask | null {
  try {
    const raw = sessionStorage.getItem(PENDING_KEY);
    if (!raw) return null;
    sessionStorage.removeItem(PENDING_KEY);
    return JSON.parse(raw) as PendingTask;
  } catch {
    return null;
  }
}
export const LOGIN_PATH = "/login?next=%2Favatar";

/** Absolute URL of a page on this web app, for QR codes. */
export function appUrl(path: string): string {
  if (typeof window === "undefined") return path;
  return new URL(path, window.location.origin).toString();
}
