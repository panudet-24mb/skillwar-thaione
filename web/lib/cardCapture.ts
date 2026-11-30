/**
 * Card capture helpers for the ID card scanner (card-ocr-camera-portable-spec.md, phase 1).
 *
 * Phase 1 has no OpenCV card detection: the card is cropped from the guide frame, and
 * "steady" means the guide area has detail (not an empty wall) and has stopped moving.
 * Pure functions here are unit tested in cardCapture.test.ts.
 */

/** ID-1 card ratio 85.6 : 54. */
export const CARD_RATIO = 85.6 / 54;
/** Guide frame width as a share of the video width (spec 2.4). */
export const GUIDE_WIDTH = 0.7;

export const POLL_MS = 100;
export const STEADY_NEED = 8; // ~0.8 s steady before capture
export const MOVE_MAX = 6; // mean grey change per pixel between polls that still counts as steady
export const DETAIL_MIN = 18; // grey standard deviation: below this the guide is empty
export const CHANGED_MIN = 20; // tile change that means the card was taken away (spec 4 step 6)
export const BURST_COUNT = 3;
export const BURST_GAP_MS = 120;
export const RETRY_GAP_MS = 1500;
export const SAMPLE_W = 96;
export const SAMPLE_H = 60;

export interface Rect {
  x: number;
  y: number;
  w: number;
  h: number;
}

/** The guide frame in video pixels: centred, GUIDE_WIDTH wide, card ratio, fitting the height. */
export function guideRect(videoW: number, videoH: number): Rect {
  let w = videoW * GUIDE_WIDTH;
  let h = w / CARD_RATIO;
  if (h > videoH * 0.9) {
    h = videoH * 0.9;
    w = h * CARD_RATIO;
  }
  return { x: (videoW - w) / 2, y: (videoH - h) / 2, w, h };
}

/** Mean absolute difference of two grey samples of equal length. */
export function meanDiff(a: Uint8ClampedArray, b: Uint8ClampedArray): number {
  let sum = 0;
  for (let i = 0; i < a.length; i++) sum += Math.abs(a[i] - b[i]);
  return a.length ? sum / a.length : 0;
}

/** Standard deviation of a grey sample: how much detail the guide area holds. */
export function detail(a: Uint8ClampedArray): number {
  if (!a.length) return 0;
  let mean = 0;
  for (const v of a) mean += v;
  mean /= a.length;
  let varSum = 0;
  for (const v of a) varSum += (v - mean) ** 2;
  return Math.sqrt(varSum / a.length);
}

/**
 * Largest mean difference over a 4x4 grid of tiles (spec 4 step 6): a small card leaving the
 * frame still changes its tile a lot even when the average over the whole image barely moves.
 */
export function maxTileDiff(a: Uint8ClampedArray, b: Uint8ClampedArray, w = SAMPLE_W, h = SAMPLE_H): number {
  const tw = Math.floor(w / 4);
  const th = Math.floor(h / 4);
  let best = 0;
  for (let ty = 0; ty < 4; ty++) {
    for (let tx = 0; tx < 4; tx++) {
      let sum = 0;
      for (let y = ty * th; y < (ty + 1) * th; y++) {
        for (let x = tx * tw; x < (tx + 1) * tw; x++) sum += Math.abs(a[y * w + x] - b[y * w + x]);
      }
      best = Math.max(best, sum / (tw * th));
    }
  }
  return best;
}

/** Laplacian variance of a grey sample: higher is sharper (spec 3.3). */
export function sharpness(a: Uint8ClampedArray, w: number, h: number): number {
  let sum = 0;
  let sq = 0;
  let n = 0;
  for (let y = 1; y < h - 1; y++) {
    for (let x = 1; x < w - 1; x++) {
      const i = y * w + x;
      const lap = a[i - w] + a[i + w] + a[i - 1] + a[i + 1] - 4 * a[i];
      sum += lap;
      sq += lap * lap;
      n++;
    }
  }
  if (!n) return 0;
  const mean = sum / n;
  return sq / n - mean * mean;
}

/** One poll of the steady tracker. */
export interface SteadyState {
  prev: Uint8ClampedArray | null;
  count: number;
}

/** Advances the tracker; returns the new state and the progress 0..1 for the "hold still" bar. */
export function trackSteady(state: SteadyState, sample: Uint8ClampedArray): { state: SteadyState; progress: number } {
  const moving = state.prev ? meanDiff(state.prev, sample) > MOVE_MAX : true;
  const empty = detail(sample) < DETAIL_MIN;
  const count = moving || empty ? 0 : state.count + 1;
  return { state: { prev: sample, count }, progress: Math.min(1, count / STEADY_NEED) };
}

/** 1103701234563 -> 1-1037-01234-56-3, the way it is printed on the card. */
export function formatThaiId(id: string): string {
  return /^\d{13}$/.test(id) ? `${id[0]}-${id.slice(1, 5)}-${id.slice(5, 10)}-${id.slice(10, 12)}-${id[12]}` : id;
}

/** Padding added around the guide frame by the capture crop, as a share of the card size. */
export const CROP_PAD = 0.04;

/**
 * Where the portrait sits on the front of a Thai ID card, in pixels of a capture crop of size w x h.
 * On the card the photo is about 25 x 30 mm at the bottom right (x 69-96 %, y 34-94 % of 85.6 x 54 mm).
 * The crop has CROP_PAD of extra border on each side, and the card is only roughly aligned with
 * the guide frame, so the region is widened a little.
 */
export function photoRegion(w: number, h: number): Rect {
  const cardW = w / (1 + 2 * CROP_PAD);
  const cardH = h / (1 + 2 * CROP_PAD);
  const left = cardW * CROP_PAD;
  const top = cardH * CROP_PAD;
  const x = left + cardW * 0.66;
  const y = top + cardH * 0.3;
  return { x, y, w: Math.min(w - x, cardW * 0.33), h: Math.min(h - y, cardH * 0.68) };
}
