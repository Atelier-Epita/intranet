import type { Category } from '../../api/salesTypes';

/** Deepest level of the categories (1 for a root one). */
export const MAX_CATEGORY_DEPTH = 6;

type Placed = Pick<Category, 'id' | 'name' | 'parent_id' | 'position'>;

/** Order of the categories of a same parent. */
export const compareCategories = (a: Placed, b: Placed) =>
  (a.position ?? 0) - (b.position ?? 0) || a.name.localeCompare(b.name) || (a.id < b.id ? -1 : 1);

export interface CategoryPlace<C> {
  category: C;
  /** 1 for a root category. */
  depth: number;
  /** "Parent › Child". */
  path: string;
}

/** Categories in tree order; the ones whose parent is missing (trash) are roots. */
export function categoryPlaces<C extends Placed>(categories: readonly C[]): CategoryPlace<C>[] {
  const ids = new Set(categories.map((c) => c.id));
  const byParent = new Map<string, C[]>();
  for (const c of categories) {
    const parent = ids.has(c.parent_id) ? c.parent_id : '';
    byParent.set(parent, [...(byParent.get(parent) ?? []), c]);
  }
  const out: CategoryPlace<C>[] = [];
  const visit = (parent: string, prefix: string, depth: number) => {
    for (const category of (byParent.get(parent) ?? []).toSorted(compareCategories)) {
      const path = prefix ? `${prefix} › ${category.name}` : category.name;
      out.push({ category, depth, path });
      visit(category.id, path, depth + 1);
    }
  };
  visit('', '', 1);
  return out;
}

/** Choices of a category select, in tree order. */
export const categoryOptions = (categories: readonly Placed[]) =>
  categoryPlaces(categories).map(({ category, path }) => ({ id: category.id, label: path }));

/** Categories that may hold `id` (every one for a new category): no cycle, depth respected. */
export function parentOptions(categories: readonly Placed[], id?: string) {
  const places = categoryPlaces(categories);
  const at = places.findIndex((p) => p.category.id === id);
  const own = places[at];
  let height = 1;
  const inside = new Set<string>();
  if (own) {
    inside.add(own.category.id);
    // Descendants follow their ancestor, one level deeper at least.
    for (const p of places.slice(at + 1)) {
      if (p.depth <= own.depth) break;
      inside.add(p.category.id);
      height = Math.max(height, p.depth - own.depth + 1);
    }
  }
  return places
    .filter((p) => !inside.has(p.category.id) && p.depth + height <= MAX_CATEGORY_DEPTH)
    .map((p) => ({ id: p.category.id, label: p.path }));
}
