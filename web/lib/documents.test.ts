import { describe, expect, it } from "vitest";
import type { Submission } from "./api";
import { OTHER_CATEGORY, categoryCounts, filterByCategory } from "./documents";

const sub = (id: number, category?: string): Submission => ({
  id, template_id: 1, template_title: "t", template_category: category, data: {}, created_at: "2026-11-30T07:00:00Z",
});

const items = [sub(3, "คำร้อง"), sub(2, "มอบอำนาจ"), sub(1, "คำร้อง"), sub(4)];

describe("document categories", () => {
  it("counts each category in order of first appearance", () => {
    expect(categoryCounts(items)).toEqual([
      { category: "คำร้อง", count: 2 },
      { category: "มอบอำนาจ", count: 1 },
      { category: OTHER_CATEGORY, count: 1 },
    ]);
  });
  it("filters by category, and empty means all", () => {
    expect(filterByCategory(items, "คำร้อง").map((s) => s.id)).toEqual([3, 1]);
    expect(filterByCategory(items, OTHER_CATEGORY).map((s) => s.id)).toEqual([4]);
    expect(filterByCategory(items, "")).toHaveLength(4);
  });
});
