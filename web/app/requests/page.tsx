"use client";

import Link from "next/link";
import { RequireLogin, StatusBadge, formatDate } from "@/components/RequestBits";
import { api } from "@/lib/api";
import { useAsync } from "@/lib/useAsync";
import { useSession } from "@/lib/useSession";

function RequestList() {
  const { user } = useSession();
  const { data, error, loading } = useAsync(() => api.listRequests(), String(user?.id ?? ""), !!user);
  if (loading) return <p className="muted">กำลังโหลด…</p>;
  if (error) return <p className="err-box" role="alert">{error}</p>;
  if (!data?.length) {
    return (
      <div className="panel">
        <p>ยังไม่มีคำขอ ถามน้องช้างเพื่อกรอกแบบฟอร์มและยื่นเรื่องได้เลย</p>
        <div className="acts"><Link className="btn" href="/chat?q=อยากยื่นคำร้องทั่วไป" data-testid="requests-start-link">เริ่มยื่นเรื่อง</Link></div>
      </div>
    );
  }
  return (
    <ul className="list" data-testid="requests-list">
      {data.map((r) => (
        <li key={String(r.id)}>
          <Link className="row-card" href={`/requests/${r.id}`} data-testid="requests-item-link">
            <span>
              <b>{r.service}</b>
              <span className="muted" style={{ display: "block" }}>
                เลขคำขอ <span className="mono">{r.request_no}</span> · อัปเดต {formatDate(r.updated_at)}
              </span>
            </span>
            <StatusBadge status={r.status} />
          </Link>
        </li>
      ))}
    </ul>
  );
}

export default function RequestsPage() {
  return (
    <div className="wrap page">
      <h1>คำขอของฉัน</h1>
      <p className="sub">ติดตามสถานะเรื่องที่ยื่นผ่าน ThaiOne</p>
      <div style={{ marginTop: "var(--space-md)" }}>
        <RequireLogin next="/requests"><RequestList /></RequireLogin>
      </div>
    </div>
  );
}
