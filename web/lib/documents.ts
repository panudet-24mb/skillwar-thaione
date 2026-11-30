import type { Submission } from "./api";

/** Shown for documents whose template has no category. */
export const OTHER_CATEGORY = "อื่น ๆ";

export const categoryOf = (s: Submission): string => s.template_category?.trim() || OTHER_CATEGORY;

/** Categories with their document counts, in the order they first appear (newest first). */
export function categoryCounts(items: Submission[]): { category: string; count: number }[] {
  const counts = new Map<string, number>();
  for (const s of items) counts.set(categoryOf(s), (counts.get(categoryOf(s)) ?? 0) + 1);
  return [...counts].map(([category, count]) => ({ category, count }));
}

/** Documents in one category; an empty category means all. */
export function filterByCategory(items: Submission[], category: string): Submission[] {
  return category ? items.filter((s) => categoryOf(s) === category) : items;
}
