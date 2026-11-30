"use client";

/**
 * Shows what was read from the ID card and asks "is this you?" before signing in.
 * A native <dialog> opened with showModal() traps focus, closes on Escape and labels itself.
 */

import { useEffect, useRef, useState } from "react";
import { api, errorMessage, type IdCardLoginResponse, type IdCardScan } from "@/lib/api";
import { formatThaiId } from "@/lib/cardCapture";
import type { CardImages } from "@/components/IdCardScanner";

export function IdCardConfirmDialog({
  scan,
  images,
  onConfirmed,
  onRescan,
}: {
  scan: IdCardScan;
  /** Captured in the browser; never sent to the server for display. */
  images: CardImages | null;
  onConfirmed: (session: IdCardLoginResponse) => void;
  onRescan: () => void;
}) {
  const [showCard, setShowCard] = useState(false);
  const ref = useRef<HTMLDialogElement>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const d = ref.current;
    if (d && !d.open) d.showModal();
    return () => d?.close();
  }, []);

  const confirm = async () => {
    setBusy(true);
    setError(null);
    try {
      onConfirmed(await api.confirmIdCard(scan.scan_token));
    } catch (err) {
      setError(errorMessage(err));
      setBusy(false);
    }
  };

  const { card } = scan;
  const row = (label: string, value: string, testId: string) => (
    <div style={{ display: "grid", gap: "0.15rem", padding: "0.6rem 0", borderBottom: "1px solid var(--color-rule, #dde1ea)" }}>
      <dt className="muted" style={{ fontSize: "0.92rem" }}>{label}</dt>
      <dd style={{ margin: 0, fontSize: "1.2rem", fontWeight: 600 }} data-testid={testId}>
        {value || <span className="muted" style={{ fontWeight: 400 }}>อ่านไม่ได้</span>}
      </dd>
    </div>
  );

  return (
    <dialog
      ref={ref}
      aria-labelledby="idcard-confirm-title"
      aria-describedby="idcard-confirm-desc"
      onCancel={(e) => {
        e.preventDefault();
        if (!busy) onRescan();
      }}
      style={{
        width: "min(32rem, calc(100vw - 2rem))",
        border: "none",
        borderRadius: "var(--radius-lg, 28px)",
        padding: "var(--space-lg, 2rem)",
        boxShadow: "0 30px 80px -30px rgba(17,26,45,.55)",
      }}
      data-testid="idcard-confirm-dialog"
    >
      <h2 id="idcard-confirm-title" style={{ marginTop: 0 }}>ข้อมูลนี้เป็นของคุณใช่ไหม</h2>
      <p id="idcard-confirm-desc" className="muted" style={{ marginTop: 0 }}>
        {scan.existing
          ? "พบบัญชีของบัตรใบนี้แล้ว กดยืนยันเพื่อเข้าสู่ระบบ"
          : "ยังไม่มีบัญชีของบัตรใบนี้ กดยืนยันเพื่อลงทะเบียนและเข้าสู่ระบบ"}
      </p>
      <div style={{ display: "flex", gap: "var(--space-md, 1.5rem)", alignItems: "flex-start", flexWrap: "wrap", margin: "0 0 var(--space-md, 1.5rem)" }}>
        {images && (
          <figure style={{ margin: 0, flex: "0 0 auto", textAlign: "center" }}>
            {/* eslint-disable-next-line @next/next/no-img-element */}
            <img
              src={showCard ? images.card : images.photo}
              alt={showCard ? "ภาพบัตรที่สแกน" : "รูปถ่ายบนบัตร"}
              style={{
                width: showCard ? "min(18rem, 70vw)" : "7.5rem",
                aspectRatio: showCard ? undefined : "5 / 6",
                objectFit: "cover",
                borderRadius: "12px",
                boxShadow: "inset 0 0 0 1px var(--color-rule, #dde1ea)",
                background: "var(--color-surface, #fff)",
                display: "block",
              }}
              data-testid="idcard-confirm-photo"
            />
            <button
              type="button"
              className="btn ghost sm"
              onClick={() => setShowCard((v) => !v)}
              style={{ marginTop: "0.5rem" }}
              aria-pressed={showCard}
            >
              {showCard ? "ดูเฉพาะรูปถ่าย" : "ดูภาพบัตรทั้งใบ"}
            </button>
          </figure>
        )}
        <dl style={{ margin: 0, flex: "1 1 14rem", minWidth: 0 }}>
          {row("เลขประจำตัวประชาชน", formatThaiId(card.card_no), "idcard-confirm-number")}
          {row("ชื่อ-นามสกุล", card.full_name, "idcard-confirm-name")}
          {row("Name", card.full_name_en, "idcard-confirm-name-en")}
        </dl>
      </div>
      {error && <p className="err-box" role="alert">{error}</p>}
      <div className="acts" style={{ display: "flex", gap: "0.75rem", flexWrap: "wrap", justifyContent: "flex-end" }}>
        <button type="button" className="btn ghost" onClick={onRescan} disabled={busy} data-testid="idcard-confirm-rescan">
          ไม่ใช่ สแกนใหม่
        </button>
        <button type="button" className="btn" onClick={confirm} disabled={busy} autoFocus data-testid="idcard-confirm-submit">
          {busy ? "กำลังยืนยัน…" : scan.existing ? "ใช่ เข้าสู่ระบบ" : "ใช่ ลงทะเบียน"}
        </button>
      </div>
      <p className="muted" style={{ fontSize: "0.82rem", marginBottom: 0 }}>
        ถ้าข้อมูลอ่านผิด กด &ldquo;ไม่ใช่ สแกนใหม่&rdquo; แล้วถือบัตรให้นิ่ง ไม่ให้แสงสะท้อน
      </p>
    </dialog>
  );
}
