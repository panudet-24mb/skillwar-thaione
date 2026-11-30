import { ImageResponse } from "next/og";

/** PNG app icons for the PWA manifest (/icon/192 and /icon/512): the mascot on the brand gradient. */
export function generateImageMetadata() {
  return [
    { id: "192", contentType: "image/png", size: { width: 192, height: 192 } },
    { id: "512", contentType: "image/png", size: { width: 512, height: 512 } },
  ];
}

export default async function Icon({ id }: { id: Promise<string | number> }) {
  const size = Number(await id) || 192;
  return new ImageResponse(
    (
      <div
        style={{
          width: "100%",
          height: "100%",
          display: "flex",
          alignItems: "center",
          justifyContent: "center",
          background: "linear-gradient(135deg, #6f7ff0 0%, #b58ae8 35%, #f3a4c4 65%, #f7d58a 100%)",
          borderRadius: size * 0.22,
        }}
      >
        <svg width={size * 0.78} height={size * 0.78} viewBox="0 0 120 120">
          <ellipse cx="22" cy="54" rx="20" ry="26" fill="#b9bdf0" />
          <ellipse cx="25" cy="54" rx="12" ry="17" fill="#f4c6d6" />
          <ellipse cx="98" cy="54" rx="20" ry="26" fill="#b9bdf0" />
          <ellipse cx="95" cy="54" rx="12" ry="17" fill="#f4c6d6" />
          <circle cx="60" cy="52" r="34" fill="#b9bdf0" />
          <path d="M58 66 C 55 86, 68 97, 80 88" fill="none" stroke="#b9bdf0" strokeWidth="13" strokeLinecap="round" />
          <ellipse cx="37" cy="64" rx="6.5" ry="4" fill="#f0a0ac" />
          <ellipse cx="83" cy="64" rx="6.5" ry="4" fill="#f0a0ac" />
          <ellipse cx="47" cy="49" rx="5" ry="6" fill="#1e2338" />
          <ellipse cx="73" cy="49" rx="5" ry="6" fill="#1e2338" />
          <circle cx="48.6" cy="46.6" r="1.8" fill="#ffffff" />
          <circle cx="74.6" cy="46.6" r="1.8" fill="#ffffff" />
        </svg>
      </div>
    ),
    { width: size, height: size },
  );
}
