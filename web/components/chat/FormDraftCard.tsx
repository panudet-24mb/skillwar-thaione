"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useRef, useState, type FormEvent } from "react";
import { api, errorMessage, type FormDraft, type FormField, type ServiceRequest, type Submission } from "@/lib/api";
import { savePendingDraft } from "@/lib/useChat";
import { useSession } from "@/lib/useSession";

/** Fields from the template; when the template cannot be loaded, fall back to the draft's keys. */
function fallbackFields(draft: FormDraft): FormField[] {
  const keys = [...new Set([...Object.keys(draft.data), ...draft.missing_fields])];
  return keys.map((key) => ({ key, label: key, type: "text", required: draft.missing_fields.includes(key) }));
}

const isLong = (f: FormField) => f.type === "textarea" || /area|long/i.test(f.type);
const inputType = (f: FormField) => (f.type === "date" ? "date" : /phone|tel/i.test(f.type) ? "tel" : "text");
const inputHint = (f: FormField) =>
  f.type === "id_card" ? "เลข 13 หลัก" : f.type === "date" ? "รูปแบบ ปปปป-ดด-วว" : f.type === "phone" ? "เบอร์มือถือ 10 หลัก" : null;

/**
 * Draft card for FR3.5: shows what the assistant filled in, lets the user fill the
 * missing fields, and submits only when the user presses confirm.
 */
export function FormDraftCard({ draft }: { draft: FormDraft }) {
  const router = useRouter();
  const { user } = useSession();
  const [fields, setFields] = useState<FormField[]>(() => fallbackFields(draft));
  const [values, setValues] = useState<Record<string, string>>(() => ({ ...draft.data }));
  const [sourceUrl, setSourceUrl] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [result, setResult] = useState<{ submission: Submission; request: ServiceRequest } | null>(null);
  const doneRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    let cancelled = false;
    api.getForm(draft.template_id).then(
      (t) => {
        if (cancelled || !t.fields?.length) return;
        setFields(t.fields);
        setSourceUrl(t.source_url || null);
      },
      () => { /* keep the fallback fields */ },
    );
    return () => { cancelled = true; };
  }, [draft.template_id]);

  useEffect(() => {
    if (result) doneRef.current?.focus();
  }, [result]);

  const missing = fields.filter((f) => f.required && !values[f.key]?.trim());
  const idBase = `draft-${draft.template_id}`;

  const confirm = async (e: FormEvent) => {
    e.preventDefault();
    setError(null);
    if (missing.length) {
      setError(`ยังขาดข้อมูล: ${missing.map((f) => f.label).join(", ")}`);
      document.getElementById(`${idBase}-${missing[0].key}`)?.focus();
      return;
    }
    if (!user) {
      savePendingDraft({ ...draft, data: values });
      router.push("/login?next=/chat");
      return;
    }
    setBusy(true);
    try {
      const submission = await api.createSubmission(draft.template_id, values);
      const request = await api.createRequest(submission.id, draft.template_title || submission.template_title);
      setResult({ submission, request });
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy(false);
    }
  };

  if (result) {
    return (
      <div className="draft" data-testid="form-draft-done">
        <div className="done-msg" role="status" tabIndex={-1} ref={doneRef}>
          <svg viewBox="0 0 24 24" aria-hidden="true"><path d="m5 12.5 4.5 4.5L19 7.5" /></svg>
          <span>ยื่นเรื่องแล้ว เลขคำขอ <b className="mono">{result.request.request_no}</b></span>
        </div>
        <div className="acts">
          <Link className="btn sm" href={`/documents/${result.submission.id}`} data-testid="form-draft-document-link">ดูเอกสาร</Link>
          <Link className="btn ghost sm" href={`/requests/${result.request.id}`} data-testid="form-draft-request-link">ติดตามคำขอ</Link>
        </div>
      </div>
    );
  }

  return (
    <form className="draft" onSubmit={confirm} noValidate aria-labelledby={`${idBase}-title`} data-testid="form-draft-card">
      <div className="bc-head">
        <h3 id={`${idBase}-title`}>ร่าง{draft.template_title}</h3>
        <span className="pill-tag">รอคุณยืนยัน</span>
      </div>
      <p className="muted">ตรวจข้อมูลที่ผู้ช่วยกรอกให้ แก้ไขหรือเติมช่องที่ขาด แล้วกดยืนยันเอง ผู้ช่วยจะไม่ยื่นเรื่องแทนคุณ</p>
      {fields.map((f) => {
        const id = `${idBase}-${f.key}`;
        const isMissing = f.required && !values[f.key]?.trim();
        const common = {
          id,
          value: values[f.key] ?? "",
          required: f.required,
          "aria-invalid": isMissing || undefined,
          onChange: (e: { target: { value: string } }) => setValues((v) => ({ ...v, [f.key]: e.target.value })),
          "data-testid": `form-draft-field-${f.key}`,
        };
        return (
          <div className={`field${isMissing ? " missing" : ""}`} key={f.key}>
            <label htmlFor={id}>{f.label}{f.required && <span className="req" aria-hidden="true"> *</span>}</label>
            {isLong(f) ? (
              <textarea {...common} rows={2} />
            ) : (
              <input {...common} type={inputType(f)} inputMode={f.type === "id_card" ? "numeric" : undefined} />
            )}
            {inputHint(f) && <small>{inputHint(f)}</small>}
          </div>
        );
      })}
      {error && <p className="err-box" role="alert">{error}</p>}
      <div className="acts">
        <button type="submit" className="btn sm" disabled={busy} data-testid="form-draft-confirm-button">
          {busy ? "กำลังยื่น…" : user ? "ยืนยันยื่นเรื่อง" : "เข้าสู่ระบบเพื่อยืนยัน"}
        </button>
        {sourceUrl && (
          <a className="btn ghost sm" href={sourceUrl} target="_blank" rel="noopener" data-testid="form-draft-source-link">แบบฟอร์มต้นฉบับ</a>
        )}
      </div>
    </form>
  );
}
