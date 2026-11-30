"use client";

import type { CctvObservation, ChatSource } from "@/lib/api";
import type { ChatMessage } from "@/lib/useChat";
import { FormDraftCard } from "./FormDraftCard";
import { CameraCards, FloodCard, LEVEL_TH, timeTh } from "./LiveCards";
import { PipelineStrip } from "./PipelineStrip";

const show = (v: unknown) => (v === null || v === undefined || v === "" ? "ไม่ระบุ" : String(v));
const showDays = (v: unknown) => (typeof v === "number" ? `${v} วัน` : show(v));
const showFee = (v: unknown) => (v === 0 ? "ไม่มี" : typeof v === "number" ? `${v.toLocaleString("th-TH")} บาท` : show(v));

function eventsText(events: unknown): string {
  if (!events) return "";
  if (Array.isArray(events)) {
    return events.map((e) => (typeof e === "string" ? e : (e as { type?: string })?.type ?? JSON.stringify(e))).join(", ");
  }
  return typeof events === "string" ? events : JSON.stringify(events);
}

export function SourcesList({ sources }: { sources: ChatSource[] }) {
  if (!sources.length) return null;
  return (
    <div className="bcard">
      <b>แหล่งข้อมูล</b>
      <ul className="src-list">
        {sources.map((s) => (
          <li key={String(s.id)}>
            <b>{s.title}</b>
            {s.agency} · ระยะเวลา {showDays(s.days)} · ค่าธรรมเนียม {showFee(s.fee)}
          </li>
        ))}
      </ul>
      <p className="bc-src">คู่มือสำหรับประชาชน (ก.พ.ร.) · ตรวจซ้ำกับหน่วยงานก่อนไปติดต่อ</p>
    </div>
  );
}

export function CctvCard({ observations }: { observations: CctvObservation[] }) {
  if (!observations.length) return null;
  return (
    <div className="bcard" data-testid="chat-cctv-card">
      <b>ข้อมูลจากกล้อง CCTV ล่าสุด</b>
      <ul className="cctv-list">
        {observations.map((o) => (
          <li key={`${o.camera_id}-${o.observed_at}`}>
            <b>{o.location_name} <span className="mono">({o.camera_id})</span></b>
            เวลา {timeTh(o.observed_at)} · รถ {o.vehicle_count} คัน · คน {o.person_count} คน
            <span className={`lvl ${o.congestion_level}`}>{LEVEL_TH[o.congestion_level] ?? o.congestion_level}</span>
            {eventsText(o.events) && <><br />เหตุที่พบ: {eventsText(o.events)}</>}
          </li>
        ))}
      </ul>
    </div>
  );
}

export function ChatMessageView({ message, compact = false }: { message: ChatMessage; compact?: boolean }) {
  if (message.role === "user") {
    return <div className="bm me"><p>{message.text}</p></div>;
  }
  const waiting = message.streaming && !message.text && !message.error;
  if (waiting && !message.trace.length) {
    return (
      <div className="bm bot typing-row" role="status" aria-label="น้องวันกำลังพิมพ์">
        <i /><i /><i />
      </div>
    );
  }
  return (
    <div className="bm bot" aria-busy={message.streaming || undefined}>
      {waiting && <div className="typing-row" aria-hidden="true"><i /><i /><i /></div>}
      {message.text && <p>{message.text}</p>}
      {message.error && (
        <p className="err-box" role="alert">
          {message.error} · ไม่แน่ใจว่าติดต่อใคร โทร 1111 หรือดูที่ info.go.th
        </p>
      )}
      <PipelineStrip trace={message.trace} streaming={message.streaming} compact={compact} />
      <CameraCards cameras={message.cameras} />
      <FloodCard stations={message.flood} />
      <SourcesList sources={message.sources} />
      <CctvCard observations={message.cctv} />
      {message.drafts.map((d, i) => <FormDraftCard key={`${d.template_id}-${i}`} draft={d} />)}
    </div>
  );
}
