"use client";

import Link from "next/link";
import { useState, type FormEvent } from "react";
import { NEXT_STATUS, RequireLogin, STATUS_TH, StatusBadge, formatDate } from "@/components/RequestBits";
import { REQUEST_STATUSES, api, errorMessage, type RequestStatus, type ServiceRequest } from "@/lib/api";
import { useAsync } from "@/lib/useAsync";

function StatusForm({ req, onChanged }: { req: ServiceRequest; onChanged: () => void }) {
  const options = NEXT_STATUS[req.status] ?? [];
  const [status, setStatus] = useState<RequestStatus | "">(options[0] ?? "");
  const [note, setNote] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const id = String(req.id);

  if (!options.length) return <p className="muted">เรื่องนี้ปิดแล้ว</p>;

  const onSubmit = async (e: FormEvent) => {
    e.preventDefault();
    if (!status) return;
    setBusy(true);
    setError(null);
    try {
      await api.adminUpdateStatus(req.id, status, note.trim() || undefined);
      setNote("");
      onChanged();
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy(false);
    }
  };

  return (
    <form onSubmit={onSubmit} aria-label={`เปลี่ยนสถานะคำขอ ${req.request_no}`}>
      <div className="field">
        <label htmlFor={`st-${id}`}>เปลี่ยนเป็น</label>
        <select id={`st-${id}`} value={status} onChange={(e) => setStatus(e.target.value as RequestStatus)} data-testid="admin-status-select">
          {options.map((s) => <option key={s} value={s}>{STATUS_TH[s]}</option>)}
        </select>
      </div>
      <div className="field">
        <label htmlFor={`note-${id}`}>หมายเหตุ (ไม่บังคับ)</label>
        <input id={`note-${id}`} value={note} onChange={(e) => setNote(e.target.value)} data-testid="admin-note-input" />
      </div>
      <button type="submit" className="btn sm" disabled={busy} data-testid="admin-status-submit">
        {busy ? "กำลังบันทึก…" : "บันทึกสถานะ"}
      </button>
      {error && <p className="err-box" role="alert" style={{ flexBasis: "100%" }}>{error}</p>}
    </form>
  );
}

function AdminList() {
  const [filter, setFilter] = useState<RequestStatus | "">("");
  const { data, error, loading, reload } = useAsync(() => api.adminListRequests(filter), filter);

  return (
    <>
      <div className="toolbar">
        <div className="field">
          <label htmlFor="filter">สถานะ</label>
          <select id="filter" value={filter} onChange={(e) => setFilter(e.target.value as RequestStatus | "")} data-testid="admin-filter-select">
            <option value="">ทั้งหมด</option>
            {REQUEST_STATUSES.map((s) => <option key={s} value={s}>{STATUS_TH[s]}</option>)}
          </select>
        </div>
        <button type="button" className="btn ghost sm" onClick={reload} data-testid="admin-reload-button">โหลดใหม่</button>
      </div>
      {loading && <p className="muted" style={{ marginTop: "var(--space-sm)" }}>กำลังโหลด…</p>}
      {error && <p className="err-box" role="alert">{error}</p>}
      {data && !data.length && <p className="muted" style={{ marginTop: "var(--space-sm)" }}>ไม่มีคำขอในสถานะนี้</p>}
      <ul className="list" data-testid="admin-request-list">
        {data?.map((r) => (
          <li key={String(r.id)} className="admin-row">
            <div className="head">
              <span>
                <b>{r.service}</b>
                <span className="muted" style={{ display: "block" }}>
                  <span className="mono">{r.request_no}</span>
                  {r.user_name || r.user_phone ? ` · ${[r.user_name, r.user_phone].filter(Boolean).join(" ")}` : ""}
                  {" · "}ยื่น {formatDate(r.created_at)}
                </span>
              </span>
              <StatusBadge status={r.status} />
            </div>
            <div className="acts" style={{ marginTop: 0 }}>
              {r.submission_id != null && (
                <Link className="btn ghost sm" href={`/documents/${r.submission_id}`} data-testid="admin-document-link">เปิดดูฟอร์ม</Link>
              )}
              <Link className="btn ghost sm" href={`/requests/${r.id}`} data-testid="admin-history-link">ประวัติ</Link>
            </div>
            <StatusForm key={r.status} req={r} onChanged={reload} />
          </li>
        ))}
      </ul>
    </>
  );
}

/** หน้าหลังบ้านสำหรับเจ้าหน้าที่ (FR7.6). The API also enforces the staff role. */
export default function AdminPage() {
  return (
    <div className="wrap page">
      <h1>หลังบ้าน · คำขอทั้งหมด</h1>
      <p className="sub">ตรวจคำขอ เปิดดูแบบฟอร์มที่กรอกแล้ว และเปลี่ยนสถานะ</p>
      <RequireLogin staff next="/admin"><AdminList /></RequireLogin>
    </div>
  );
}
