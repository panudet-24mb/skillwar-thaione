/**
 * Thai speech in and out for the avatar mode (FR7.4): Web Speech recognition (th-TH),
 * the ElevenLabs voice from POST /tts for replies, recorded clips for the fixed phrases from
 * the mockup, and speechSynthesis (th-TH) when neither is available.
 */
import { API_BASE } from "./api";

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

/**
 * Text as it should be read aloud: drops the "ที่มา: ..." source line, [S1] citation tags,
 * markdown marks and links, so the voice reads only the answer.
 */
export function cleanForSpeech(text: string): string {
  return text
    .replace(/[^\S\n]*\**\s*(?:แหล่ง)?ที่มา\s*\**\s*[:：][^\n]*/g, "")
    .replace(/\[S\d+\]/gi, "")
    .replace(/\[([^\]]+)\]\((?:https?:\/\/|\/)[^)]*\)/g, "$1")
    .replace(/https?:\/\/\S+/g, "")
    .replace(/[*#_`>|]/g, " ")
    .replace(/\s+/g, " ")
    .trim();
}

/** ElevenLabs accepts up to 600 characters per request (POST /tts); stay under it. */
export const VOICE_CHUNK = 500;

/** Fetches one MP3 clip from the core API (ElevenLabs behind a server cache). */
export async function fetchVoice(text: string, signal?: AbortSignal): Promise<Blob> {
  const res = await fetch(`${API_BASE}/tts`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ text }),
    signal,
  });
  if (!res.ok) throw new Error(`tts ${res.status}`);
  const blob = await res.blob();
  if (!blob.size) throw new Error("tts empty");
  return blob;
}

export interface VoiceHooks {
  onStart?: () => void;
  onEnd?: () => void;
  /** Called with the text not yet spoken when /tts or playback fails. */
  onFail: (rest: string) => void;
}

/**
 * Plays text with the ElevenLabs voice, chunk by chunk, fetching the next chunk while one plays.
 * Returns stop(); after stop no hook is called.
 */
export function playVoice(text: string, hooks: VoiceHooks): { stop: () => void } {
  const parts = chunkForSpeech(cleanForSpeech(text), VOICE_CHUNK).flatMap((p) => {
    const out: string[] = [];
    for (let i = 0; i < p.length; i += VOICE_CHUNK) out.push(p.slice(i, i + VOICE_CHUNK));
    return out;
  });
  const ctrl = new AbortController();
  let stopped = false;
  let audio: HTMLAudioElement | null = null;
  let url: string | null = null;
  let settle: ((ok: boolean) => void) | null = null;
  const dropUrl = () => {
    if (url) URL.revokeObjectURL(url);
    url = null;
  };
  const stop = () => {
    stopped = true;
    ctrl.abort();
    if (audio) {
      audio.onended = audio.onerror = null;
      audio.pause();
      audio = null;
    }
    dropUrl();
    settle?.(false);
  };
  const get = (i: number) => {
    const p = fetchVoice(parts[i], ctrl.signal);
    p.catch(() => {}); // handled when awaited
    return p;
  };

  void (async () => {
    if (!parts.length) {
      hooks.onEnd?.();
      return;
    }
    let next = get(0);
    for (let i = 0; i < parts.length; i++) {
      let blob: Blob;
      try {
        blob = await next;
      } catch {
        if (!stopped) hooks.onFail(parts.slice(i).join(" "));
        return;
      }
      if (stopped) return;
      if (i + 1 < parts.length) next = get(i + 1);
      dropUrl();
      url = URL.createObjectURL(blob);
      const a = new Audio(url);
      audio = a;
      const ok = await new Promise<boolean>((resolve) => {
        settle = resolve;
        a.onended = () => resolve(true);
        a.onerror = () => resolve(false);
        a.play().then(() => { if (i === 0) hooks.onStart?.(); }, () => resolve(false));
      });
      settle = null;
      if (stopped) return;
      if (!ok) {
        audio = null;
        dropUrl();
        hooks.onFail(parts.slice(i).join(" "));
        return;
      }
    }
    audio = null;
    dropUrl();
    hooks.onEnd?.();
  })();
  return { stop };
}

let current: { stop: () => void } | null = null;
let currentEnd: (() => void) | undefined;

/** Stops whatever speakWithVoice is playing (voice clip or speechSynthesis) and tells its caller. */
export function stopVoice() {
  current?.stop();
  current = null;
  if (canSpeak()) speechSynthesis.cancel();
  const end = currentEnd;
  currentEnd = undefined;
  end?.();
}

/**
 * Reads a reply aloud with the ElevenLabs voice; falls back to speechSynthesis th-TH
 * when /tts is not available. Stops any reply already playing first.
 */
export function speakWithVoice(text: string, hooks: { onStart?: () => void; onEnd?: () => void } = {}) {
  stopVoice();
  let ended = false;
  const onEnd = () => {
    if (ended) return;
    ended = true;
    if (currentEnd === onEnd) currentEnd = undefined;
    hooks.onEnd?.();
  };
  currentEnd = onEnd;
  const handle = playVoice(text, {
    onStart: hooks.onStart,
    onEnd,
    onFail: (rest) => {
      if (current !== handle) return;
      current = null;
      if (!canSpeak()) {
        onEnd();
        return;
      }
      const parts = chunkForSpeech(rest);
      if (!parts.length) {
        onEnd();
        return;
      }
      parts.forEach((p, i) => {
        const u = new SpeechSynthesisUtterance(p);
        u.lang = "th-TH";
        if (i === 0 && hooks.onStart) u.onstart = hooks.onStart;
        if (i === parts.length - 1) u.onend = u.onerror = onEnd;
        speechSynthesis.speak(u);
      });
    },
  });
  current = handle;
  return handle;
}

export interface Speaker {
  /** lang is a BCP 47 tag; Thai (th-TH) when omitted. */
  speak(text: string, clip?: string, lang?: string): void;
  stop(): void;
}

/** Speaks with a recorded clip when there is one, else the ElevenLabs voice (/tts), else speechSynthesis. */
export function createSpeaker(hooks: { onStart: () => void; onEnd: () => void }): Speaker {
  let audio: HTMLAudioElement | null = null;
  let voice: { stop: () => void } | null = null;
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
    voice?.stop();
    voice = null;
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
    const parts = chunkForSpeech(cleanForSpeech(text));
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
        const handle = playVoice(text, {
          onStart: hooks.onStart,
          onEnd: () => { if (voice === handle) voice = null; hooks.onEnd(); },
          onFail: (rest) => {
            if (voice !== handle) return;
            voice = null;
            synth(rest, lang);
          },
        });
        voice = handle;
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
