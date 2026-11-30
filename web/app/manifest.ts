import type { MetadataRoute } from "next";

/** PWA manifest (FR7.2): installable on phones, opens straight into the app. */
export default function manifest(): MetadataRoute.Manifest {
  return {
    name: "ThaiOne · ทุกเรื่องในไทย จบที่เดียว",
    short_name: "ThaiOne",
    description: "ถามเรื่องราชการกับน้องวัน กรอกแบบฟอร์ม ยื่นคำขอ และติดตามสถานะ",
    lang: "th",
    start_url: "/",
    scope: "/",
    display: "standalone",
    background_color: "#fafcff",
    theme_color: "#fafcff",
    icons: [
      { src: "/icon/192", sizes: "192x192", type: "image/png", purpose: "any" },
      { src: "/icon/512", sizes: "512x512", type: "image/png", purpose: "any" },
      { src: "/icons/icon-maskable.svg", sizes: "any", type: "image/svg+xml", purpose: "maskable" },
      { src: "/icons/icon.svg", sizes: "any", type: "image/svg+xml", purpose: "any" },
    ],
    shortcuts: [
      { name: "ถามตอบกับน้องช้าง", url: "/chat" },
      { name: "คุยกับ avatar", url: "/avatar" },
      { name: "คำขอของฉัน", url: "/requests" },
    ],
  };
}
