"use client";

import { useSyncExternalStore } from "react";
import { AUTH_EVENT, getStoredUserRaw, type User } from "./api";

function subscribe(onChange: () => void): () => void {
  window.addEventListener(AUTH_EVENT, onChange);
  window.addEventListener("storage", onChange);
  return () => {
    window.removeEventListener(AUTH_EVENT, onChange);
    window.removeEventListener("storage", onChange);
  };
}

/** Raw JSON string is the snapshot (stable between renders); parsed below. */
const getSnapshot = () => getStoredUserRaw() ?? "";
const getServerSnapshot = () => "\u0000";

export interface Session {
  /** false during server render and hydration, before localStorage is read */
  ready: boolean;
  user: User | null;
}

export function useSession(): Session {
  const raw = useSyncExternalStore(subscribe, getSnapshot, getServerSnapshot);
  if (raw === "\u0000") return { ready: false, user: null };
  if (!raw) return { ready: true, user: null };
  try {
    return { ready: true, user: JSON.parse(raw) as User };
  } catch {
    return { ready: true, user: null };
  }
}
