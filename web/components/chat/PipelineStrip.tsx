"use client";

import { useId, useState } from "react";
import type { TraceEvent } from "@/lib/api";
import { STEP_LABEL_TH, describeData, formatMs, summarizeTrace, type StepState } from "@/lib/pipeline";

const STATE_TH: Record<StepState, string> = {
  pending: "รอ",
  running: "กำลังทำ",
  done: "เสร็จ",
  error: "ผิดพลาด",
};

const STATUS_TH: Record<TraceEvent["status"], string> = { start: "เริ่ม", done: "เสร็จ", error: "ผิดพลาด" };

/**
 * Compact view of the orchestration behind one answer:
 * ① จำแนกคำถาม · ② ค้นข้อมูล · ③ สร้างคำตอบ, updated live while the answer streams.
 * The full event log (with each step's data) opens below on request.
 */
export function PipelineStrip({
  trace,
  streaming,
  compact = false,
}: {
  trace: TraceEvent[];
  streaming: boolean;
  compact?: boolean;
}) {
  const [open, setOpen] = useState(false);
  const logId = useId();
  if (!trace.length) return null;
  const steps = summarizeTrace(trace, streaming);
  const running = steps.find((s) => s.state === "running");
  const total = trace.reduce((sum, t) => (t.status !== "start" && t.ms ? sum + t.ms : sum), 0);

  return (
    <div className={`pipe${compact ? " compact" : ""}`} data-testid="chat-pipeline">
      <div className="pipe-head">
        <span className="pipe-k">ขั้นตอนของ AI</span>
        {!streaming && total > 0 && <span className="pipe-total">รวม {formatMs(total)}</span>}
        {!compact && (
          <button
            type="button"
            className="pipe-toggle"
            aria-expanded={open}
            aria-controls={logId}
            onClick={() => setOpen((o) => !o)}
            data-testid="chat-pipeline-toggle"
          >
            {open ? "ซ่อนรายละเอียด" : "ดูรายละเอียด"}
          </button>
        )}
      </div>
      <ol className="pipe-steps">
        {steps.map((s) => (
          <li key={s.step} className={`pipe-step ${s.state}`} data-step={s.step} data-state={s.state}>
            <span className="pipe-n" aria-hidden="true">{s.marker}</span>
            <span className="pipe-body">
              <b>{s.label}</b>
              <span className="sr"> ({STATE_TH[s.state]})</span>
              {s.ms !== undefined && <small className="pipe-ms">{formatMs(s.ms)}</small>}
              {!compact && s.detail && <span className="pipe-detail" title={s.detail}>{s.detail}</span>}
            </span>
          </li>
        ))}
      </ol>
      {compact && running?.detail && <p className="pipe-now">{running.detail}</p>}
      <span className="sr" role="status">
        {running ? `กำลัง${running.label}` : streaming ? "" : "AI ทำครบทุกขั้นแล้ว"}
      </span>
      {!compact && open && (
        <ol className="pipe-log" id={logId} data-testid="chat-pipeline-log">
          {trace.map((t, i) => (
            <li key={`${t.step}-${i}`} className={t.status}>
              <b>{STEP_LABEL_TH[t.step] ?? t.step}</b> · {STATUS_TH[t.status]}
              {t.ms !== undefined && <> · {formatMs(t.ms)}</>}
              {t.detail && <span className="pipe-log-detail">{t.detail}</span>}
              {describeData(t.data) && <code className="pipe-log-data">{describeData(t.data)}</code>}
            </li>
          ))}
        </ol>
      )}
    </div>
  );
}
