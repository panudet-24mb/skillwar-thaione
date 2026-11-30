import type { Metadata, Viewport } from "next";
import Link from "next/link";
import { Suspense } from "react";
import "./tokens.css";
import "./globals.css";
import "./app.css";
import "./kiosk.css";
import { IconSprite } from "@/components/Icons";
import { SiteHeader } from "@/components/SiteHeader";
import { RevealObserver, ServiceWorkerRegister } from "@/components/ClientEffects";

export const metadata: Metadata = {
  title: "ThaiOne · ทุกเรื่องในไทย จบที่เดียว",
  description:
    "ThaiOne: ตัวกลาง AI ระหว่างประชาชน ชาวต่างชาติ เอกชน และภาครัฐ ถาม ทำเอกสาร ยื่นคำขอ และติดตามสถานะได้ในที่เดียว",
  appleWebApp: { capable: true, title: "ThaiOne", statusBarStyle: "default" },
};

export const viewport: Viewport = {
  themeColor: "#fafcff",
  width: "device-width",
  initialScale: 1,
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="th" className="js">
      <head>
        <link rel="preconnect" href="https://fonts.googleapis.com" />
        <link rel="preconnect" href="https://fonts.gstatic.com" crossOrigin="" />
        {/* eslint-disable-next-line @next/next/no-page-custom-font -- same Google Fonts link as the mockup */}
        <link
          href="https://fonts.googleapis.com/css2?family=Anuphan:wght@500;600;700&family=IBM+Plex+Mono:wght@500&family=IBM+Plex+Sans+Thai+Looped:wght@400;500;600;700&display=swap"
          rel="stylesheet"
        />
        <noscript>
          <style>{`.js .reveal{opacity:1!important;transform:none!important}`}</style>
        </noscript>
      </head>
      <body>
        <IconSprite />
        <a href="#main" className="skip">
          ข้ามไปยังเนื้อหาหลัก
        </a>
        <p className="notice" role="note">
          <b>ระบบสาธิต</b> ยังไม่ใช่เว็บไซต์ทางราชการ การเข้าสู่ระบบใช้เบอร์โทรอย่างเดียว ยังไม่มี OTP
        </p>
        <Suspense
          fallback={
            <header className="nav">
              <div className="pill"><Link href="/" className="logo"><i aria-hidden="true" />ThaiOne</Link></div>
            </header>
          }
        >
          <SiteHeader />
        </Suspense>
        <main id="main">{children}</main>
        <ServiceWorkerRegister />
        <Suspense fallback={null}>
          <RevealObserver />
        </Suspense>
      </body>
    </html>
  );
}
