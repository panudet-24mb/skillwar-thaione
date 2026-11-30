/**
 * Thai speech in and out for the avatar mode (FR7.4): Web Speech recognition (th-TH)
 * and speechSynthesis (th-TH), with recorded clips for the fixed phrases from the mockup.
 */

/* Minimal typings: Web Speech recognition is not in every TypeScript DOM lib. */
export interface RecognitionResultEvent {
  results: ArrayLike<ArrayLike<{ transcript: string }> & { isFinal: boolean }>;
}
export interface Recognition {
  lang: string;
  interimResults: boolean;
  maxAlternatives: number;
  continuous: boolean;
  onstart: (() => void) | null;
  onresult: ((e: RecognitionResultEvent) => void) | null;
  onerror: ((e: { error: string }) => void) | null;
  onend: (() => void) | null;
  start(): void;
  stop(): void;
  abort(): void;
}
type RecognitionCtor = new () => Recognition;

export function getRecognitionCtor(): RecognitionCtor | null {
  if (typeof window === "undefined") return null;
  const w = window as unknown as { SpeechRecognition?: RecognitionCtor; webkitSpeechRecognition?: RecognitionCtor };
  return w.SpeechRecognition ?? w.webkitSpeechRecognition ?? null;
}

export const canSpeak = () => typeof window !== "undefined" && "speechSynthesis" in window;

/** Fixed phrases recorded with ElevenLabs in the mockup (public/assets/voice). */
export const PHRASES = {
  greeting: {
    text: "สวัสดีค่ะ น้องวันเป็นผู้ช่วยของ ThaiOne ถามเรื่องราชการหรือบริการต่าง ๆ ได้เลย เช่น ทำบัตรประชาชน แจ้งเกิด หรือต่อใบขับขี่ค่ะ",
    clip: "/assets/voice/c191c6f22360.mp3",
  },
  noMic: {
    text: "เบราว์เซอร์นี้ยังฟังเสียงไม่ได้ค่ะ ลองใช้ Google Chrome หรือพิมพ์ข้อความแทนนะคะ",
    clip: "/assets/voice/6755e74e10f7.mp3",
  },
  micDenied: {
    text: "ยังใช้ไมโครโฟนไม่ได้ค่ะ ลองอนุญาตไมค์ในเบราว์เซอร์ หรือพิมพ์ข้อความแทนนะคะ",
    clip: "/assets/voice/30695199ea68.mp3",
  },
  network: {
    text: "ระบบฟังเสียงต้องต่ออินเทอร์เน็ตค่ะ ลองพิมพ์ข้อความแทนนะคะ",
    clip: "/assets/voice/6e8c41cda1ce.mp3",
  },
} as const;

/** Splits long Thai text into chunks; Chrome cuts utterances that run too long. */
export function chunkForSpeech(text: string, max = 180): string[] {
  const words = text.replace(/[*#_`>]/g, " ").split(/\s+/).filter(Boolean);
  const out: string[] = [];
  let cur = "";
  for (const w of words) {
    if (cur && cur.length + w.length + 1 > max) {
      out.push(cur);
      cur = w;
    } else cur = cur ? `${cur} ${w}` : w;
  }
  if (cur) out.push(cur);
  return out;
}

export interface Speaker {
  /** lang is a BCP 47 tag; Thai (th-TH) when omitted. */
  speak(text: string, clip?: string, lang?: string): void;
  stop(): void;
}

/** Speaks with a recorded clip when there is one, else speechSynthesis th-TH. */
export function createSpeaker(hooks: { onStart: () => void; onEnd: () => void }): Speaker {
  let audio: HTMLAudioElement | null = null;
  let voices: SpeechSynthesisVoice[] = [];
  const pick = () => {
    voices = speechSynthesis.getVoices();
  };
  const voiceFor = (lang: string) => {
    const base = lang.slice(0, 2).toLowerCase();
    return voices.find((v) => v.lang.toLowerCase().startsWith(base)) ?? null;
  };
  if (canSpeak()) {
    pick();
    speechSynthesis.addEventListener("voiceschanged", pick);
  }
  const stop = () => {
    if (audio) {
      audio.onended = audio.onerror = null;
      audio.pause();
      audio = null;
    }
    if (canSpeak()) speechSynthesis.cancel();
  };
  const synth = (text: string, lang = "th-TH") => {
    if (!canSpeak()) {
      hooks.onEnd();
      return;
    }
    const parts = chunkForSpeech(text);
    if (!parts.length) {
      hooks.onEnd();
      return;
    }
    parts.forEach((p, i) => {
      const u = new SpeechSynthesisUtterance(p);
      u.lang = lang;
      const voice = voiceFor(lang);
      if (voice) u.voice = voice;
      if (i === 0) u.onstart = hooks.onStart;
      if (i === parts.length - 1) u.onend = u.onerror = hooks.onEnd;
      speechSynthesis.speak(u);
    });
  };
  return {
    stop,
    speak(text, clip, lang) {
      stop();
      if (!clip) {
        synth(text, lang);
        return;
      }
      const a = new Audio(clip);
      audio = a;
      a.onplay = hooks.onStart;
      a.onended = () => { if (audio === a) audio = null; hooks.onEnd(); };
      const fallback = () => {
        if (audio !== a) return; // already handled, or stopped
        audio = null;
        synth(text, lang);
      };
      a.onerror = fallback;
      a.play().catch(fallback);
    },
  };
}
