"use client";

import Link from "next/link";
import type { ReactNode } from "react";
import type { RequestStatus } from "@/lib/api";
import { useSession } from "@/lib/useSession";

export const STATUS_TH: Record<RequestStatus, string> = {
  submitted: "ยื่นแล้ว",
  in_review: "กำลังตรวจสอบ",
  approved: "อนุมัติ",
  rejected: "ไม่อนุมัติ",
  completed: "เสร็จสิ้น",
};

/** Next statuses staff can choose, following the backend state machine. */
export const NEXT_STATUS: Record<RequestStatus, RequestStatus[]> = {
  submitted: ["in_review"],
  in_review: ["approved", "rejected"],
  approved: ["completed"],
  rejected: ["completed"],
  completed: [],
};

export function StatusBadge({ status }: { status: RequestStatus }) {
  return <span className={`badge ${status}`}>{STATUS_TH[status] ?? status}</span>;
}

export const formatDate = (iso?: string) => {
  if (!iso) return "";
  const d = new Date(iso);
  return Number.isNaN(d.getTime()) ? iso : d.toLocaleString("th-TH", { dateStyle: "medium", timeStyle: "short" });
};

/** Renders children only for a signed-in user (and staff when `staff` is set). */
export function RequireLogin({ children, staff, next }: { children: ReactNode; staff?: boolean; next: string }) {
  const { ready, user } = useSession();
  if (!ready) return <p className="muted">กำลังโหลด…</p>;
  if (!user) {
    return (
      <div className="panel">
        <p>กรุณาเข้าสู่ระบบก่อน</p>
        <div className="acts">
          <Link className="btn" href={`/login?next=${encodeURIComponent(next)}`} data-testid="require-login-link">เข้าสู่ระบบ</Link>
        </div>
      </div>
    );
  }
  if (staff && user.role !== "staff") {
    return <p className="err-box" role="alert">หน้านี้สำหรับเจ้าหน้าที่เท่านั้น</p>;
  }
  return <>{children}</>;
}
