"use client";

import Link from "next/link";
import { useState } from "react";
import { RequireLogin, formatDate } from "@/components/RequestBits";
import { api } from "@/lib/api";
import { categoryCounts, categoryOf, filterByCategory } from "@/lib/documents";
import { useAsync } from "@/lib/useAsync";
import { useSession } from "@/lib/useSession";

/** Every form the user confirmed, newest first, grouped by document category. */
function DocumentList() {
  const { user } = useSession();
  const { data, error, loading } = useAsync(() => api.listSubmissions(), String(user?.id ?? ""), !!user);
  const [category, setCategory] = useState("");

  if (loading) return <p className="muted">กำลังโหลด…</p>;
  if (error) return <p className="err-box" role="alert">{error}</p>;
  if (!data?.length) {
    return (
      <div className="panel">
        <p>ยังไม่มีเอกสาร ถามน้องวันเพื่อกรอกแบบฟอร์ม แล้วกดยืนยันในการ์ดร่างฟอร์ม</p>
        <div className="acts">
          <Link className="btn" href="/chat?q=อยากยื่นคำร้องทั่วไป" data-testid="documents-start-link">เริ่มกรอกแบบฟอร์ม</Link>
        </div>
      </div>
    );
  }

  const counts = categoryCounts(data);
  const shown = filterByCategory(data, category);

  return (
    <>
      <div className="quick" role="group" aria-label="หมวดหมู่เอกสาร" style={{ marginBottom: "var(--space-sm)" }}>
        <button type="button" className="qr" aria-pressed={category === ""} onClick={() => setCategory("")} data-testid="documents-category-all">
          ทั้งหมด ({data.length})
        </button>
        {counts.map((c) => (
          <button
            key={c.category}
            type="button"
            className="qr"
            aria-pressed={category === c.category}
            onClick={() => setCategory(c.category)}
            data-testid="documents-category"
          >
            {c.category} ({c.count})
          </button>
        ))}
      </div>
      <ul className="list" data-testid="documents-list">
        {shown.map((s) => (
          <li key={String(s.id)}>
            <Link className="row-card" href={`/documents/${s.id}`} data-testid="documents-item-link">
              <span style={{ minWidth: 0 }}>
                <b>{s.template_title}</b>
                <span className="muted" style={{ display: "block" }}>
                  {s.data.subject || s.data.matter || "ไม่มีหัวเรื่อง"} · กรอกเมื่อ {formatDate(s.created_at)}
                </span>
              </span>
              <span className="badge category" style={{ whiteSpace: "nowrap" }}>{categoryOf(s)}</span>
            </Link>
          </li>
        ))}
      </ul>
    </>
  );
}

export default function DocumentsPage() {
  return (
    <div className="wrap page">
      <h1>เอกสารของฉัน</h1>
      <p className="sub">ประวัติแบบฟอร์มที่เคยกรอกและยื่น แยกตามหมวดหมู่ เปิดเพื่อพิมพ์ได้</p>
      <div style={{ marginTop: "var(--space-md)" }}>
        <RequireLogin next="/documents"><DocumentList /></RequireLogin>
      </div>
    </div>
  );
}
