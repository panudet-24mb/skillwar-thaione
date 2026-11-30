"use client";

import { useParams } from "next/navigation";
import { Suspense, useRef } from "react";
import { RequireLogin, formatDate } from "@/components/RequestBits";
import { api } from "@/lib/api";
import { useAsync } from "@/lib/useAsync";

/** Printable document of a filled form (FR7.5); the HTML comes from the API. */
function DocumentView({ id }: { id: string }) {
  const frame = useRef<HTMLIFrameElement>(null);
  const { data: sub, error } = useAsync(() => api.getSubmission(id), id);
  const url = api.documentUrl(id);
  const print = () => {
    try {
      frame.current?.contentWindow?.print();
    } catch {
      window.open(url, "_blank", "noopener");
    }
  };
  return (
    <>
      {sub && (
        <p className="sub">{sub.template_title} · กรอกเมื่อ {formatDate(sub.created_at)}</p>
      )}
      {error && <p className="err-box" role="alert">{error}</p>}
      <div className="acts" style={{ marginBottom: "var(--space-sm)" }}>
        <button type="button" className="btn sm" onClick={print} data-testid="document-print-button">พิมพ์</button>
        <a className="btn ghost sm" href={url} target="_blank" rel="noopener" data-testid="document-open-link">เปิดในแท็บใหม่</a>
      </div>
      <iframe ref={frame} className="doc-frame" src={url} title="เอกสารแบบฟอร์มที่กรอกแล้ว" data-testid="document-frame" />
    </>
  );
}

function DocumentScreen() {
  const { id } = useParams<{ id: string }>();
  return <RequireLogin next={`/documents/${id}`}><DocumentView id={id} /></RequireLogin>;
}

export default function DocumentPage() {
  return (
    <div className="wrap page">
      <h1>เอกสารแบบฟอร์ม</h1>
      <Suspense fallback={<p className="muted">กำลังโหลด…</p>}>
        <DocumentScreen />
      </Suspense>
    </div>
  );
}
