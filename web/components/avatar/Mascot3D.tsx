"use client";

import { useEffect, useRef } from "react";
import { ElephantSvg } from "@/components/Icons";
import type { Mascot } from "@/lib/mascot";

/**
 * 3D "น้องวัน". three.js is imported only in the browser, after mount; the flat SVG
 * stays visible when WebGL is missing or loading fails.
 */
export default function Mascot3D({ onReady, label }: { onReady: (m: Mascot | null) => void; label: string }) {
  const stageRef = useRef<HTMLDivElement>(null);
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const readyRef = useRef(onReady);
  useEffect(() => {
    readyRef.current = onReady;
  });

  useEffect(() => {
    let mascot: Mascot | null = null;
    let cancelled = false;
    (async () => {
      const [{ startMascot }, { hasWebGL2 }] = await Promise.all([import("@/lib/mascot"), import("@/lib/heroRibbons")]);
      if (!hasWebGL2()) return;
      const THREE = await import("three");
      if (cancelled || !canvasRef.current || !stageRef.current) return;
      mascot = startMascot(THREE, canvasRef.current, stageRef.current);
      readyRef.current(mascot);
      mascot.setState("wave");
    })().catch((err: unknown) => console.warn("3D mascot off", err));
    return () => {
      cancelled = true;
      readyRef.current(null);
      mascot?.dispose();
    };
  }, []);

  return (
    <div className="stage3d" ref={stageRef}>
      <span className="buddy-fallback" aria-hidden="true"><ElephantSvg /></span>
      <canvas ref={canvasRef} aria-hidden="true" />
      <span className="state" role="status" aria-live="polite">{label}</span>
    </div>
  );
}
