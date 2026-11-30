"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useEffect, useRef, useState } from "react";
import { clearSession } from "@/lib/api";
import { useSession } from "@/lib/useSession";
import { AlertsBell } from "./AlertsBell";

const FONT_SIZES = [
  { value: "100%", label: "ตัวอักษรเล็ก", style: { fontSize: "0.8rem" } },
  { value: "112.5%", label: "ตัวอักษรปกติ", style: undefined },
  { value: "137.5%", label: "ตัวอักษรใหญ่", style: { fontSize: "1.2rem" } },
];

export function SiteHeader() {
  const pathname = usePathname();
  const router = useRouter();
  const { user } = useSession();
  const [open, setOpen] = useState(false);
  const [fontSize, setFontSize] = useState("112.5%");
  const [scrolled, setScrolled] = useState(false);
  const menuBtn = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    const onScroll = () => setScrolled(window.scrollY > 40);
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        setOpen((o) => {
          if (o) menuBtn.current?.focus();
          return false;
        });
      }
    };
    window.addEventListener("scroll", onScroll, { passive: true });
    document.addEventListener("keydown", onKey);
    return () => {
      window.removeEventListener("scroll", onScroll);
      document.removeEventListener("keydown", onKey);
    };
  }, []);

  const pickFont = (value: string) => {
    document.documentElement.style.setProperty("--fs-root", value);
    setFontSize(value);
  };

  const logout = () => {
    clearSession();
    router.push("/");
  };

  const current = (href: string) => (pathname === href ? "page" : undefined);
  const links = [
    { href: "/#who", label: "ใครใช้ได้" },
    { href: "/#kiosk", label: "ตู้ ThaiOne" },
    { href: "/#services", label: "บริการ" },
    { href: "/requests", label: "คำขอของฉัน" },
    { href: "/documents", label: "เอกสารของฉัน" },
    ...(user?.role === "staff" ? [{ href: "/admin", label: "หลังบ้าน" }] : []),
  ];

  return (
    <header className={`nav${scrolled ? " scrolled" : ""}`}>
      <div className="pill">
        <Link href="/" className="logo" aria-label="ThaiOne หน้าแรก" data-testid="nav-home-link">
          <i aria-hidden="true" />
          ThaiOne
        </Link>
        <button
          ref={menuBtn}
          className="menu-btn"
          type="button"
          aria-expanded={open}
          aria-controls="links"
          onClick={() => setOpen((o) => !o)}
          data-testid="nav-menu-button"
        >
          เมนู
        </button>
        <ul className={`links${open ? " open" : ""}`} id="links" onClick={() => setOpen(false)}>
          {links.map((l) => (
            <li key={l.href}>
              <Link href={l.href} aria-current={current(l.href)} data-testid={`nav-link-${l.href.replace(/[^a-z]/g, "")}`}>
                {l.label}
              </Link>
            </li>
          ))}
        </ul>
      </div>
      <div className="right">
        <nav className="mode" aria-label="โหมดผู้ช่วย">
          <Link href="/chat" aria-current={current("/chat")} data-testid="mode-chat-link">
            <span className="lbl-long">ถามตอบกับ</span>น้องช้าง
          </Link>
          <Link href="/avatar" aria-current={current("/avatar")} data-testid="mode-avatar-link">
            <span className="lbl-long">คุยกับ </span>avatar
          </Link>
        </nav>
        <AlertsBell />
        <div className="fs" role="group" aria-label="ขนาดตัวอักษร">
          {FONT_SIZES.map((f) => (
            <button
              key={f.value}
              type="button"
              aria-pressed={fontSize === f.value}
              aria-label={f.label}
              style={f.style}
              onClick={() => pickFont(f.value)}
              data-testid={`font-size-${f.value.replace(/\D/g, "")}`}
            >
              ก
            </button>
          ))}
        </div>
        {user ? (
          <span className="acct">
            <Link
              className="btn ghost sm"
              href="/profile"
              aria-current={current("/profile")}
              title="ดูข้อมูลของฉัน"
              style={{ maxWidth: "12rem", overflow: "hidden", textOverflow: "ellipsis", whiteSpace: "nowrap" }}
              data-testid="nav-profile-link"
            >
              {user.name || user.phone || "ข้อมูลของฉัน"}
            </Link>
            <button type="button" className="btn ghost sm" onClick={logout} title={`ออกจากระบบ${user.name ? ` (${user.name})` : user.phone ? ` (${user.phone})` : ""}`} data-testid="nav-logout-button">
              ออกจากระบบ
            </button>
          </span>
        ) : (
          <Link className="btn dark sm cta" href={`/login?next=${encodeURIComponent(pathname || "/")}`} data-testid="nav-login-link">
            เข้าสู่ระบบ
          </Link>
        )}
      </div>
    </header>
  );
}
