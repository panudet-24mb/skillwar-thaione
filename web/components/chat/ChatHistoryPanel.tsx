"use client";

/** Past conversations of the signed-in user (GET /chat/sessions); picking one opens it. */

import Link from "next/link";
import { formatDate } from "@/components/RequestBits";
import { api, type ChatSession } from "@/lib/api";
import { useAsync } from "@/lib/useAsync";
import { useSession } from "@/lib/useSession";

export function ChatHistoryPanel({
  currentId,
  onOpen,
  onClose,
  refreshKey,
}: {
  currentId: string | null;
  onOpen: (s: ChatSession) => void;
  onClose: () => void;
  /** Changes when a reply finishes, so a new conversation shows up. */
  refreshKey: string;
}) {
  const { user } = useSession();
  const { data, error, loading } = useAsync(() => api.chatSessions(), `${user?.id ?? ""}#${refreshKey}`, !!user);

  return (
    <section className="panel" aria-labelledby="chat-history-title" style={{ maxHeight: "60vh", overflowY: "auto" }} data-testid="chat-history-panel">
      <div style={{ display: "flex", alignItems: "center", gap: "0.5rem", marginBottom: "0.5rem" }}>
        <h2 id="chat-history-title" style={{ margin: 0, flex: 1, fontSize: "var(--text-lg)" }}>ประวัติแชท</h2>
        <button type="button" className="btn ghost sm" onClick={onClose} data-testid="chat-history-close">ปิด</button>
      </div>
      {!user && (
        <p>
          เข้าสู่ระบบเพื่อเก็บและดูประวัติแชท{" "}
          <Link href="/login?next=/chat" data-testid="chat-history-login">เข้าสู่ระบบ</Link>
        </p>
      )}
      {user && loading && <p className="muted">กำลังโหลด…</p>}
      {user && error && <p className="err-box" role="alert">{error}</p>}
      {user && data && data.length === 0 && <p className="muted">ยังไม่มีประวัติแชท</p>}
      {user && data && data.length > 0 && (
        <ul className="list" style={{ margin: 0 }}>
          {data.map((s) => (
            <li key={s.session_id}>
              <button
                type="button"
                className="row-card"
                onClick={() => onOpen(s)}
                aria-current={s.session_id === currentId ? "true" : undefined}
                style={{ width: "100%", textAlign: "left", cursor: "pointer" }}
                data-testid="chat-history-item"
              >
                <span style={{ minWidth: 0 }}>
                  <b style={{ display: "block", overflow: "hidden", textOverflow: "ellipsis", whiteSpace: "nowrap" }}>
                    {s.title || "บทสนทนา"}
                  </b>
                  <span className="muted" style={{ display: "block", fontSize: "var(--text-sm)" }}>
                    {formatDate(s.last_at)} · {s.message_count} ข้อความ
                    {s.session_id === currentId ? " · กำลังเปิด" : ""}
                  </span>
                </span>
              </button>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
