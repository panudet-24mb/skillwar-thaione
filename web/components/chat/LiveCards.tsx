"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useState } from "react";
import {
  ALERTS_REFRESH_EVENT,
  ApiError,
  api,
  apiAssetUrl,
  errorMessage,
  type CctvCamera,
  type FloodStation,
} from "@/lib/api";
import { useSession } from "@/lib/useSession";

export const LEVEL_TH: Record<string, string> = {
  low: "คล่องตัว", medium: "ปานกลาง", moderate: "ปานกลาง", high: "หนาแน่น", severe: "ติดขัดมาก", unknown: "ไม่ทราบ",
};

const FLOOD_TH: Record<string, string> = { normal: "ปกติ", warning: "เฝ้าระวัง", critical: "วิกฤต", unknown: "ไม่ทราบ" };

export const timeTh = (iso: string) => {
  const d = new Date(iso);
  return !iso || Number.isNaN(d.getTime()) ? iso || "ไม่ระบุเวลา" : d.toLocaleString("th-TH", { dateStyle: "medium", timeStyle: "short" });
};

const meters = (v: number | null | undefined) => (typeof v === "number" ? `${v.toFixed(2)} ม.` : "ไม่ระบุ");

/** The latest frame from one camera; shows a plain placeholder when the image cannot load. */
function CameraFrame({ camera }: { camera: CctvCamera }) {
  const [failed, setFailed] = useState(false);
  const src = apiAssetUrl(camera.frame_url, camera.captured_at);
  if (!src || failed) {
    return <div className="cam-fig cam-none" role="img" aria-label={`ไม่มีภาพจากกล้อง ${camera.name_th}`}>ไม่มีภาพจากกล้อง</div>;
  }
  return (
    <figure className="cam-fig">
      {/* next/image would need every API host in remotePatterns; frames are already sized by the API */}
      {/* eslint-disable-next-line @next/next/no-img-element */}
      <img
        src={src}
        alt={`ภาพจากกล้อง CCTV ${camera.name_th} เวลา ${timeTh(camera.captured_at)}`}
        width={640}
        height={360}
        loading="lazy"
        decoding="async"
        onError={() => setFailed(true)}
      />
      <figcaption className="cam-live">ภาพล่าสุด</figcaption>
    </figure>
  );
}

type FollowState = { kind: "idle" | "busy" | "done" | "error"; text?: string };

/** "ติดตามจุดนี้": subscribes to alerts for the camera's place, or sends a guest to log in first. */
export function FollowButton({ place }: { place: string }) {
  const { ready, user } = useSession();
  const pathname = usePathname();
  const [state, setState] = useState<FollowState>({ kind: "idle" });

  if (ready && !user) {
    return (
      <Link
        className="btn ghost sm"
        href={`/login?next=${encodeURIComponent(pathname || "/chat")}`}
        data-testid="chat-cctv-follow-login-link"
      >
        เข้าสู่ระบบเพื่อติดตามจุดนี้
      </Link>
    );
  }

  const follow = async () => {
    setState({ kind: "busy" });
    try {
      await api.subscribeAlerts(place);
      setState({ kind: "done", text: `ติดตาม${place}แล้ว จะแจ้งเตือนเมื่อรถติดหรือน้ำท่วม` });
      window.dispatchEvent(new Event(ALERTS_REFRESH_EVENT));
    } catch (err) {
      const text = err instanceof ApiError && err.status === 404 ? "ยังไม่มีกล้องสำหรับจุดนี้" : errorMessage(err);
      setState({ kind: "error", text });
    }
  };

  return (
    <span className="follow">
      <button
        type="button"
        className="btn dark sm"
        onClick={follow}
        disabled={!ready || state.kind === "busy" || state.kind === "done"}
        aria-pressed={state.kind === "done"}
        data-testid="chat-cctv-follow-button"
      >
        {state.kind === "done" ? "ติดตามแล้ว" : state.kind === "busy" ? "กำลังติดตาม…" : "ติดตามจุดนี้"}
      </button>
      <span className={state.kind === "error" ? "follow-msg err" : "follow-msg"} role="status">
        {state.text ?? ""}
      </span>
    </span>
  );
}

export function CameraCards({ cameras }: { cameras: CctvCamera[] }) {
  if (!cameras.length) return null;
  return (
    <div className="bcard" data-testid="chat-cctv-camera-card">
      <b>กล้อง CCTV ที่ AI ดูให้</b>
      <ul className="cam-list">
        {cameras.map((c) => {
          const level = c.assessment?.congestion_level ?? "unknown";
          return (
            <li key={c.key} data-testid="chat-cctv-camera" data-camera-key={c.key}>
              <CameraFrame camera={c} />
              <div className="cam-info">
                <b>
                  {c.name_th}
                  <span className={`lvl ${level}`}>{LEVEL_TH[level] ?? level}</span>
                </b>
                <span className="muted">
                  {c.location && <>{c.location} · </>}เวลา {timeTh(c.captured_at)}
                  {c.assessment && <> · รถประมาณ {c.assessment.vehicle_estimate.toLocaleString("th-TH")} คัน</>}
                  {c.assessment?.standing_water && <> · <span className="wet">มีน้ำท่วมขัง</span></>}
                </span>
                {c.assessment?.summary && <p className="cam-sum">{c.assessment.summary}</p>}
                <FollowButton place={c.name_th} />
              </div>
            </li>
          );
        })}
      </ul>
    </div>
  );
}

export function FloodCard({ stations }: { stations: FloodStation[] }) {
  if (!stations.length) return null;
  const alerting = stations.filter((s) => s.flood_level === "warning" || s.flood_level === "critical");
  return (
    <div className="bcard" data-testid="chat-flood-card">
      <b>สถานการณ์น้ำจากสถานีวัดระดับน้ำ</b>
      {alerting.length === 0 ? (
        <p className="muted">ตรวจ {stations.length} สถานี ระดับน้ำปกติทุกจุด</p>
      ) : (
        <ul className="flood-list">
          {alerting.map((s) => (
            <li key={s.code} className={s.flood_level}>
              <b>
                {s.name_th} <span className="mono">({s.code})</span>
                <span className={`lvl flood-${s.flood_level}`}>{FLOOD_TH[s.flood_level] ?? s.flood_level}</span>
              </b>
              ระดับน้ำ {meters(s.level_m)} · เฝ้าระวัง {meters(s.warning_m)} · วิกฤต {meters(s.critical_m)} · เวลา {timeTh(s.measured_at)}
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
