"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { RequireLogin } from "@/components/RequestBits";
import { api, clearSession, type User } from "@/lib/api";
import { useAsync } from "@/lib/useAsync";
import { useSession } from "@/lib/useSession";

const ROLE_LABEL: Record<User["role"], string> = { citizen: "ประชาชน", staff: "เจ้าหน้าที่" };

function Row({ label, value, testId }: { label: string; value?: string; testId: string }) {
  return (
    <div style={{ display: "grid", gap: "0.15rem", padding: "0.75rem 0", borderBottom: "1px solid var(--color-rule, #dde1ea)" }}>
      <dt className="muted" style={{ fontSize: "0.92rem" }}>{label}</dt>
      <dd style={{ margin: 0, fontSize: "1.15rem", fontWeight: 600 }} data-testid={testId}>
        {value || <span className="muted" style={{ fontWeight: 400 }}>ไม่มีข้อมูล</span>}
      </dd>
    </div>
  );
}

function Profile() {
  const router = useRouter();
  const { user: stored } = useSession();
  // GET /me so the page shows the server's current data, not only what was saved at sign-in.
  const { data, error, loading } = useAsync(() => api.me(), String(stored?.id ?? ""), !!stored);
  const user = data ?? stored;

  if (loading && !user) return <p className="muted">กำลังโหลด…</p>;
  if (error) return <p className="err-box" role="alert">{error}</p>;
  if (!user) return null;

  const initial = (user.name || user.name_en || "?").replace(/^(นาย|นางสาว|นาง|น\.ส\.|Mr\.|Mrs\.|Miss|Ms\.)\s*/, "").charAt(0);
  const fromCard = !!user.national_id_masked;

  const logout = () => {
    clearSession();
    router.push("/");
  };

  return (
    <div className="panel" style={{ maxWidth: "34rem" }} data-testid="profile-panel">
      <div style={{ display: "flex", alignItems: "center", gap: "var(--space-sm, 1rem)", marginBottom: "var(--space-sm, 1rem)" }}>
        <span
          aria-hidden="true"
          style={{
            width: "3.5rem",
            height: "3.5rem",
            borderRadius: "999px",
            display: "grid",
            placeItems: "center",
            fontSize: "1.5rem",
            fontWeight: 700,
            background: "var(--pastel-sky, #d8f4ff)",
            color: "var(--tone-sky, #00669b)",
            flex: "0 0 auto",
          }}
        >
          {initial}
        </span>
        <div style={{ minWidth: 0 }}>
          <h2 style={{ margin: 0, overflowWrap: "anywhere" }} data-testid="profile-name">{user.name || user.name_en || "ผู้ใช้ ThaiOne"}</h2>
          <span className="muted">{ROLE_LABEL[user.role] ?? user.role}</span>
        </div>
      </div>
      <dl style={{ margin: 0 }}>
        <Row label="ชื่อ-นามสกุล" value={user.name} testId="profile-name-th" />
        <Row label="Name" value={user.name_en} testId="profile-name-en" />
        <Row label="เลขประจำตัวประชาชน" value={user.national_id_masked} testId="profile-national-id" />
        {user.phone && <Row label="เบอร์มือถือ" value={user.phone} testId="profile-phone" />}
        <Row label="วิธีเข้าสู่ระบบ" value={fromCard ? "สแกนบัตรประชาชน" : "เบอร์มือถือ"} testId="profile-method" />
      </dl>
      {fromCard && (
        <p className="muted" style={{ marginTop: "var(--space-sm, 1rem)" }}>
          เลขบัตรเก็บแบบเข้ารหัส หน้านี้แสดงแค่ 3 หลักท้าย ระบบใช้เลขเต็มเติมในแบบฟอร์มที่คุณยื่นเท่านั้น
        </p>
      )}
      <div className="acts" style={{ display: "flex", gap: "0.75rem", flexWrap: "wrap" }}>
        <Link className="btn" href="/requests" data-testid="profile-requests-link">คำขอของฉัน</Link>
        <button type="button" className="btn ghost" onClick={logout} data-testid="profile-logout-button">ออกจากระบบ</button>
      </div>
    </div>
  );
}

export default function ProfilePage() {
  return (
    <div className="wrap page">
      <h1>ข้อมูลของฉัน</h1>
      <p className="sub">ข้อมูลจากบัตรประชาชนที่ใช้เข้าสู่ระบบ</p>
      <div style={{ marginTop: "var(--space-md)" }}>
        <RequireLogin next="/profile"><Profile /></RequireLogin>
      </div>
    </div>
  );
}
