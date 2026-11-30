"use client";

import QRCode from "qrcode";
import { useMemo } from "react";

/** QR code drawn as SVG squares (V7), so it prints sharp and needs no network. */
export function Qr({ value, label, size = 168 }: { value: string; label: string; size?: number }) {
  const cells = useMemo(() => {
    try {
      const { modules } = QRCode.create(value, { errorCorrectionLevel: "M" });
      return { n: modules.size, data: modules.data };
    } catch {
      return null;
    }
  }, [value]);
  if (!cells) return null;
  const quiet = 2;
  const dim = cells.n + quiet * 2;
  const rects: string[] = [];
  for (let y = 0; y < cells.n; y++) {
    for (let x = 0; x < cells.n; x++) {
      if (cells.data[y * cells.n + x]) rects.push(`M${x + quiet} ${y + quiet}h1v1h-1z`);
    }
  }
  return (
    <svg className="k-qr" role="img" aria-label={label} viewBox={`0 0 ${dim} ${dim}`} width={size} height={size} shapeRendering="crispEdges">
      <rect width={dim} height={dim} fill="#fff" />
      <path d={rects.join("")} fill="#111827" />
    </svg>
  );
}
