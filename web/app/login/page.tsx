"use client";

import { useRouter, useSearchParams } from "next/navigation";
import { Suspense, useCallback, useEffect, useLayoutEffect, useState, type FormEvent } from "react";
import { IdCardConfirmDialog } from "@/components/IdCardConfirmDialog";
import { IdCardScanner, type CardImages } from "@/components/IdCardScanner";
import { api, errorMessage, saveSession, type IdCardLoginResponse, type IdCardScan } from "@/lib/api";

const PHONE_RE = /^0[689]\d{8}$/;

/** Only same-site paths are allowed as the post-login target. */
function safeNext(next: string | null): string {
  return next && next.startsWith("/") && !next.startsWith("//") ? next : "/requests";
}

/** Staff accounts are phone-based (STAFF_PHONES); citizens sign in with their ID card. */
function StaffLogin({ next }: { next: string | null }) {
  const router = useRouter();
  const [phone, setPhone] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  // Next.js keeps hidden pages alive (Activity); on a shared kiosk the next person must not
  // see the previous phone number or a stuck "signing in" button.
  useLayoutEffect(() => () => {
    setPhone("");
    setError(null);
    setBusy(false);
  }, []);

  const onSubmit = async (e: FormEvent) => {
    e.preventDefault();
    const p = phone.replace(/[\s-]/g, "");
    if (!PHONE_RE.test(p)) {
      setError("กรอกเบอร์มือถือ 10 หลัก ขึ้นต้นด้วย 06 08 หรือ 09");
      return;
    }
    setBusy(true);
    setError(null);
    try {
      const session = await api.login(p);
      saveSession(session);
      router.push(session.user.role === "staff" && !next ? "/admin" : safeNext(next));
    } catch (err) {
      setError(errorMessage(err));
      setBusy(false);
    }
  };

  return (
    <details style={{ maxWidth: "30rem", margin: "var(--space-xl) auto 0" }}>
      <summary className="muted" style={{ cursor: "pointer", minHeight: "44px" }}>สำหรับเจ้าหน้าที่</summary>
      <form className="panel" onSubmit={onSubmit} noValidate style={{ marginTop: "var(--space-sm)" }}>
        <div className="field">
          <label htmlFor="phone">เบอร์มือถือเจ้าหน้าที่</label>
          <input id="phone" type="tel" inputMode="numeric" autoComplete="tel" value={phone} onChange={(e) => setPhone(e.target.value)} data-testid="login-phone-input" />
        </div>
        {error && <p className="err-box" role="alert">{error}</p>}
        <div className="acts">
          <button type="submit" className="btn" disabled={busy} data-testid="login-submit-button">
            {busy ? "กำลังเข้าสู่ระบบ…" : "เข้าสู่ระบบเจ้าหน้าที่"}
          </button>
        </div>
      </form>
    </details>
  );
}

function LoginScreen() {
  const router = useRouter();
  const params = useSearchParams();
  const next = params.get("next");
  const [scan, setScan] = useState<IdCardScan | null>(null);
  const [images, setImages] = useState<CardImages | null>(null);
  // Changing the key remounts the scanner, which starts a fresh scan.
  const [attempt, setAttempt] = useState(0);

  const onScanned = useCallback((s: IdCardScan, imgs: CardImages) => {
    setScan(s);
    setImages(imgs);
  }, []);
  const reset = useCallback(() => {
    setScan(null);
    setImages(null);
    setAttempt((n) => n + 1);
  }, []);
  const onConfirmed = useCallback(
    (session: IdCardLoginResponse) => {
      saveSession(session);
      // Next.js keeps this page's state when it navigates away (Cache Components), so clear the
      // scan now; otherwise the old card and "กำลังยืนยัน…" come back on the next visit.
      reset();
      router.push(safeNext(next));
    },
    [router, next, reset],
  );
  // Leaving the page (navigation or hidden by Next.js) drops any scan not yet confirmed.
  useEffect(() => reset, [reset]);

  return (
    <>
      <IdCardScanner key={attempt} onScanned={onScanned} />
      {scan && <IdCardConfirmDialog scan={scan} images={images} onConfirmed={onConfirmed} onRescan={reset} />}
      <p className="muted" style={{ maxWidth: "40rem", margin: "var(--space-sm) auto 0", textAlign: "center" }} role="note">
        ครั้งแรกที่สแกน ระบบจะลงทะเบียนให้เอง ครั้งต่อไปสแกนบัตรใบเดิมเพื่อเข้าสู่ระบบ
        ระบบเก็บเลขบัตรแบบเข้ารหัส และใช้เติมเลขบัตรในแบบฟอร์มให้คุณเท่านั้น ไม่เก็บภาพบัตร
      </p>
      <p className="muted" style={{ maxWidth: "40rem", margin: "var(--space-2xs) auto 0", textAlign: "center" }}>
        ระบบสาธิต: การสแกนบัตรไม่ได้พิสูจน์ว่าบัตรเป็นของจริง ใครถือบัตรหรือภาพบัตรของคุณก็เข้าบัญชีได้
      </p>
      <StaffLogin next={next} />
    </>
  );
}

export default function LoginPage() {
  return (
    <div className="wrap page">
      <div className="center">
        <h1>เข้าสู่ระบบด้วยบัตรประชาชน</h1>
        <p className="sub">ไม่ต้องกรอกข้อมูล แค่ถือบัตรประชาชนด้านหน้าให้กล้องเห็น</p>
      </div>
      <Suspense fallback={null}>
        <LoginScreen />
      </Suspense>
    </div>
  );
}
