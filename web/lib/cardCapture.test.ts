import { describe, expect, it } from "vitest";
import {
  CARD_RATIO,
  SAMPLE_H,
  SAMPLE_W,
  STEADY_NEED,
  detail,
  formatThaiId,
  guideRect,
  photoRegion,
  maxTileDiff,
  meanDiff,
  sharpness,
  trackSteady,
  type SteadyState,
} from "./cardCapture";

const n = SAMPLE_W * SAMPLE_H;
const flat = (v: number) => new Uint8ClampedArray(n).fill(v);
/** Stripes give a sample with detail, like printed text on a card. */
const stripes = (offset = 0) => {
  const a = new Uint8ClampedArray(n);
  for (let i = 0; i < n; i++) a[i] = ((i + offset) % 8) < 4 ? 40 : 220;
  return a;
};

describe("guideRect", () => {
  it("is centred with the card ratio", () => {
    const r = guideRect(1920, 1080);
    expect(r.w / r.h).toBeCloseTo(CARD_RATIO, 5);
    expect(r.x + r.w / 2).toBeCloseTo(960, 5);
    expect(r.h).toBeLessThanOrEqual(1080 * 0.9);
  });
  it("fits a portrait video", () => {
    const r = guideRect(720, 1280);
    expect(r.w).toBeLessThanOrEqual(720);
    expect(r.w / r.h).toBeCloseTo(CARD_RATIO, 5);
  });
});

describe("samples", () => {
  it("meanDiff and detail", () => {
    expect(meanDiff(flat(10), flat(30))).toBe(20);
    expect(detail(flat(100))).toBe(0);
    expect(detail(stripes())).toBeGreaterThan(50);
  });
  it("maxTileDiff catches a change in one tile", () => {
    const a = flat(100);
    const b = flat(100);
    for (let y = 0; y < SAMPLE_H / 4; y++) for (let x = 0; x < SAMPLE_W / 4; x++) b[y * SAMPLE_W + x] = 200;
    expect(meanDiff(a, b)).toBeLessThan(10);
    expect(maxTileDiff(a, b)).toBeCloseTo(100, 0);
  });
  it("sharpness is higher for sharp detail", () => {
    expect(sharpness(stripes(), SAMPLE_W, SAMPLE_H)).toBeGreaterThan(sharpness(flat(128), SAMPLE_W, SAMPLE_H));
  });
});

describe("trackSteady", () => {
  const run = (samples: Uint8ClampedArray[]) => {
    let state: SteadyState = { prev: null, count: 0 };
    let progress = 0;
    for (const s of samples) ({ state, progress } = trackSteady(state, s));
    return progress;
  };
  it("fills up when a detailed card holds still", () => {
    expect(run(Array.from({ length: STEADY_NEED + 1 }, () => stripes()))).toBe(1);
  });
  it("stays empty for an empty guide", () => {
    expect(run(Array.from({ length: STEADY_NEED + 1 }, () => flat(120)))).toBe(0);
  });
  it("resets when the card moves", () => {
    const moving = Array.from({ length: STEADY_NEED + 1 }, (_, i) => stripes(i * 4));
    expect(run(moving)).toBe(0);
  });
});

describe("formatThaiId", () => {
  it("groups 13 digits the way the card prints them", () => {
    expect(formatThaiId("1103701234563")).toBe("1-1037-01234-56-3");
  });
  it("leaves anything else as it is", () => {
    expect(formatThaiId("12345")).toBe("12345");
  });
});

describe("photoRegion", () => {
  it("is the bottom-right portrait area inside the crop", () => {
    const w = 1400;
    const h = Math.round(w / CARD_RATIO);
    const r = photoRegion(w, h);
    expect(r.x).toBeGreaterThan(w * 0.6);
    expect(r.x + r.w).toBeLessThanOrEqual(w);
    expect(r.y + r.h).toBeLessThanOrEqual(h);
    // A portrait is taller than wide.
    expect(r.h).toBeGreaterThan(r.w);
  });
});
