"use client";

import { useRouter, useSearchParams } from "next/navigation";
import { Suspense, useLayoutEffect, useState, type FormEvent } from "react";
import { api, errorMessage, saveSession } from "@/lib/api";

const PHONE_RE = /^0[689]\d{8}$/;

/** Only same-site paths are allowed as the post-login target. */
function safeNext(next: string | null): string {
  return next && next.startsWith("/") && !next.startsWith("//") ? next : "/requests";
}

function LoginForm() {
  const router = useRouter();
  const params = useSearchParams();
  const [phone, setPhone] = useState("");
  const [name, setName] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  // Next.js keeps hidden pages alive (Activity); on a shared kiosk the next person must not
  // see the previous phone number or a stuck "signing in" button.
  useLayoutEffect(() => () => {
    setPhone("");
    setName("");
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
      const session = await api.login(p, name.trim() || undefined);
      saveSession(session);
      router.push(session.user.role === "staff" && !params.get("next") ? "/admin" : safeNext(params.get("next")));
    } catch (err) {
      setError(errorMessage(err));
      setBusy(false);
    }
  };

  return (
    <form className="panel" onSubmit={onSubmit} noValidate style={{ maxWidth: "30rem", margin: "var(--space-lg) auto 0" }}>
      <div className="field">
        <label htmlFor="phone">เบอร์มือถือ</label>
        <input
          id="phone"
          type="tel"
          inputMode="numeric"
          autoComplete="tel"
          placeholder="08xxxxxxxx"
          value={phone}
          onChange={(e) => setPhone(e.target.value)}
          aria-describedby="phone-note"
          required
          data-testid="login-phone-input"
        />
        <small id="phone-note">ใช้เบอร์ที่ติดต่อได้ เจ้าหน้าที่จะใช้ติดต่อกลับเรื่องคำขอ</small>
      </div>
      <div className="field">
        <label htmlFor="name">ชื่อ-นามสกุล (ไม่บังคับ)</label>
        <input id="name" autoComplete="name" value={name} onChange={(e) => setName(e.target.value)} data-testid="login-name-input" />
        <small>ใช้เติมในแบบฟอร์มให้อัตโนมัติ</small>
      </div>
      {error && <p className="err-box" role="alert">{error}</p>}
      <div className="acts">
        <button type="submit" className="btn" disabled={busy} data-testid="login-submit-button">
          {busy ? "กำลังเข้าสู่ระบบ…" : "เข้าสู่ระบบ"}
        </button>
      </div>
      <p className="muted" style={{ marginTop: "var(--space-sm)" }} role="note">
        ระบบสาธิต: เข้าสู่ระบบด้วยเบอร์โทรอย่างเดียว ยังไม่มี OTP ใครรู้เบอร์ก็เข้าบัญชีนั้นได้ อย่ากรอกข้อมูลจริงที่เป็นความลับ
      </p>
    </form>
  );
}

export default function LoginPage() {
  return (
    <div className="wrap page">
      <div className="center">
        <h1>เข้าสู่ระบบ</h1>
        <p className="sub">เข้าสู่ระบบเพื่อยื่นเรื่องและติดตามคำขอของคุณ</p>
      </div>
      <Suspense fallback={null}>
        <LoginForm />
      </Suspense>
    </div>
  );
}
