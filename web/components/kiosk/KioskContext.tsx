"use client";

import { createContext, useContext } from "react";
import type { HandbookItem, InputMode, KioskMeta, UsageEvent } from "@/lib/api";
import type { Lang, TEXT } from "@/lib/kiosk";
import type { MascotState } from "@/lib/mascot";

export type Screen =
  | { name: "home" }
  | { name: "search"; q?: string }
  | { name: "service"; item: HandbookItem }
  | { name: "talk"; question?: string }
  | { name: "tasks"; service?: { title: string; handbookId: string } };

export interface SlipData {
  title: string;
  lines: [string, string][];
  next?: string[];
  qr?: string;
  ref?: string;
}

export type Phase = "idle" | "listen" | "think" | "talk";

export interface KioskApi {
  lang: Lang;
  t: (typeof TEXT)["th"];
  speechLang: string;
  /** Speaks when the voice reply toggle is on, and always shows the caption. */
  say: (text: string, clip?: string) => void;
  /** Speaks because the person asked (read-aloud button), even with voice replies off. */
  readAloud: (text: string) => void;
  stopSpeech: () => void;
  setPhase: (p: Phase) => void;
  mascot: (s: MascotState) => void;
  go: (s: Screen) => void;
  back: () => void;
  usage: (event: UsageEvent, category?: string) => void;
  meta: () => KioskMeta;
  setInputMode: (m: InputMode) => void;
  /** The journey on screen, so help can log against it and a timeout can pause it while it is open. */
  setJourneyId: (id: number | null, open?: boolean) => void;
  /** What the read-aloud button in the bottom bar reads for this screen. */
  setScreenSpeech: (text: string) => void;
  print: (slip: SlipData) => void;
  endSession: () => void;
}

export const KioskContext = createContext<KioskApi | null>(null);

export function useKiosk(): KioskApi {
  const ctx = useContext(KioskContext);
  if (!ctx) throw new Error("useKiosk must be used inside the kiosk shell");
  return ctx;
}
