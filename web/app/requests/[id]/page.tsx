"use client";

import Link from "next/link";
import { useParams } from "next/navigation";
import { Suspense } from "react";
import { RequireLogin, STATUS_TH, StatusBadge, formatDate } from "@/components/RequestBits";
import { api } from "@/lib/api";
import { useAsync } from "@/lib/useAsync";

function RequestDetail({ id }: { id: string }) {
  const { data: r, error, loading } = useAsync(() => api.getRequest(id), id);
  if (loading) return <p className="muted">กำลังโหลด…</p>;
  if (error) return <p className="err-box" role="alert">{error}</p>;
  if (!r) return null;
  const history = [...(r.history ?? [])].sort((a, b) => a.changed_at.localeCompare(b.changed_at));
  return (
    <div className="panel" data-testid="request-detail">
      <div className="who">
        <h2 style={{ fontSize: "var(--text-xl)" }}>{r.service}</h2>
        <StatusBadge status={r.status} />
      </div>
      <dl className="kv">
        <dt>เลขคำขอ</dt><dd className="mono">{r.request_no}</dd>
        <dt>ยื่นเมื่อ</dt><dd>{formatDate(r.created_at)}</dd>
        <dt>อัปเดตล่าสุด</dt><dd>{formatDate(r.updated_at)}</dd>
      </dl>
      <h3 style={{ marginTop: "var(--space-md)", fontSize: "var(--text-lg)" }}>ประวัติสถานะ</h3>
      {history.length ? (
        <ol className="timeline">
          {history.map((h, i) => (
            <li key={`${h.changed_at}-${i}`}>
              <StatusBadge status={h.to_status} />
              <span>
                {h.from_status ? `${STATUS_TH[h.from_status] ?? h.from_status} เป็น ${STATUS_TH[h.to_status] ?? h.to_status}` : "ยื่นเรื่อง"}
                <span className="muted" style={{ display: "block" }}>{formatDate(h.changed_at)}{h.note ? ` · ${h.note}` : ""}</span>
              </span>
            </li>
          ))}
        </ol>
      ) : (
        <p className="muted">ยังไม่มีการเปลี่ยนสถานะ</p>
      )}
      <div className="acts">
        {r.submission_id != null && (
          <Link className="btn sm" href={`/documents/${r.submission_id}`} data-testid="request-document-link">ดูเอกสาร</Link>
        )}
        <Link className="btn ghost sm" href="/requests" data-testid="request-back-link">กลับไปคำขอของฉัน</Link>
      </div>
    </div>
  );
}

function RequestScreen() {
  const { id } = useParams<{ id: string }>();
  return <RequireLogin next={`/requests/${id}`}><RequestDetail id={id} /></RequireLogin>;
}

export default function RequestPage() {
  return (
    <div className="wrap page">
      <h1>รายละเอียดคำขอ</h1>
      <div style={{ marginTop: "var(--space-md)" }}>
        <Suspense fallback={<p className="muted">กำลังโหลด…</p>}>
          <RequestScreen />
        </Suspense>
      </div>
    </div>
  );
}
