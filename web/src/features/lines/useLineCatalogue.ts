import { useQueries } from '@tanstack/react-query';
import type {
  Category,
  EffectiveCategory,
  EffectiveOptionGroup,
  Product,
  ProductConfiguration,
} from '../../api/salesTypes';
import { useSession } from '../../app/SessionContext';
import { Permissions as P } from '../../lib/permissions';
import {
  configurationQuery,
  effectiveQuery,
  productQuery,
  useAllCategories,
} from '../sales/queries';

/** Deepest level of an option below its root line. */
export const MAX_OPTION_DEPTH = 4;

const STALE = 5 * 60_000;

/** Catalogue article of a line; `category_id` spares a request when it is known. */
export interface CatalogueRef {
  product_id: string;
  category_id?: string;
}

/** What the catalogue says about the articles of a form. */
export interface LineCatalogue {
  /** The user may read the catalogue. */
  allowed: boolean;
  /** Something is still on its way: an option may seem refused, or missing. */
  isLoading: boolean;
  configurationOf: (productId: string) => ProductConfiguration | undefined;
  /** Settings of the category of an article, inherited ones included. */
  effectiveOf: (ref: CatalogueRef) => EffectiveCategory | undefined;
  categoryOf: (ref: CatalogueRef) => string;
  /** Whether a category is a group or one of its descendants. */
  covers: (group: string, category: string) => boolean;
}

const NO_CONFIGURATION: ProductConfiguration = { fields: [], option_groups: [] };

const distinct = (ids: readonly string[]) => [...new Set(ids)].filter(Boolean);

/** Whether `category` is `group` or below it. */
export function coversCategory(
  parents: ReadonlyMap<string, string>,
  group: string,
  category: string,
): boolean {
  const seen = new Set<string>();
  let current: string | undefined = category;
  while (current && !seen.has(current)) {
    if (current === group) return true;
    seen.add(current);
    current = parents.get(current);
  }
  return false;
}

export const parentsOf = (categories: readonly Pick<Category, 'id' | 'parent_id'>[]) =>
  new Map(categories.map((c) => [c.id, c.parent_id]));

/** Reads, once each, the settings of the articles named by the lines. */
export function useLineCatalogue(refs: readonly CatalogueRef[]): LineCatalogue {
  const { can } = useSession();
  const allowed = can(P.salesProductRead);
  const products = allowed ? distinct(refs.map((r) => r.product_id)) : [];
  const configurations = useQueries({
    queries: products.map((id) => ({ ...configurationQuery(id), staleTime: STALE })),
    combine: (results) => ({
      isLoading: results.some((r) => r.isLoading),
      byProduct: new Map(results.map((r, i) => [products[i] ?? '', r.data])),
    }),
  });
  const unknown = distinct(refs.filter((r) => !r.category_id).map((r) => r.product_id));
  const details = useQueries({
    queries: (allowed ? unknown : []).map(productQuery),
    combine: (results) => ({
      isLoading: results.some((r) => r.isLoading),
      byProduct: new Map(
        results.flatMap((r) => (r.data ? [[r.data.id, r.data] as [string, Product]] : [])),
      ),
    }),
  });
  const categoryOf = (ref: CatalogueRef) =>
    ref.category_id || details.byProduct.get(ref.product_id)?.category_id || '';
  const used = allowed ? distinct(refs.map(categoryOf)) : [];
  const effective = useQueries({
    queries: used.map((id) => ({ ...effectiveQuery(id), staleTime: STALE })),
    combine: (results) => new Map(results.map((r, i) => [used[i] ?? '', r.data])),
  });
  const withGroups = [...configurations.byProduct.values()].some(
    (c) => (c?.option_groups.length ?? 0) > 0,
  );
  const parents = parentsOf(useAllCategories({ enabled: allowed && withGroups, staleTime: STALE }));
  return {
    allowed,
    isLoading: configurations.isLoading || details.isLoading || (withGroups && parents.size === 0),
    configurationOf: (id) => (id ? configurations.byProduct.get(id) : NO_CONFIGURATION),
    effectiveOf: (ref) => effective.get(categoryOf(ref)),
    categoryOf,
    covers: (group, category) => coversCategory(parents, group, category),
  };
}

/** Options of a line sorted by the group they belong to. */
export interface GroupedOptions<L> {
  groups: { group: EffectiveOptionGroup; options: L[]; isFull: boolean }[];
  /** Options the article does not accept (any more). */
  others: L[];
}

export function groupOptions<L extends CatalogueRef>(
  catalogue: LineCatalogue,
  parent: CatalogueRef,
  options: readonly L[],
): GroupedOptions<L> {
  const groups = catalogue.configurationOf(parent.product_id)?.option_groups ?? [];
  const covered = (g: EffectiveOptionGroup) =>
    options.filter((o) => catalogue.covers(g.category_id, catalogue.categoryOf(o)));
  // Each option is listed once, but counts for every group that covers it.
  const listed = new Set<L>();
  const out = groups.map((group) => {
    const all = covered(group);
    const own = all.filter((o) => !listed.has(o));
    for (const o of own) listed.add(o);
    return { group, options: own, isFull: group.max > 0 && all.length >= group.max };
  });
  return { groups: out, others: options.filter((o) => !listed.has(o)) };
}

/** Whether `parent` takes one more option of this article besides `siblings`. */
export function acceptsOption(
  catalogue: LineCatalogue,
  parent: CatalogueRef,
  option: CatalogueRef,
  siblings: readonly CatalogueRef[],
): boolean {
  const category = catalogue.categoryOf(option);
  const groups = (catalogue.configurationOf(parent.product_id)?.option_groups ?? []).filter((g) =>
    catalogue.covers(g.category_id, category),
  );
  return (
    groups.length > 0 &&
    groups.every(
      (g) =>
        g.max === 0 ||
        siblings.filter((s) => catalogue.covers(g.category_id, catalogue.categoryOf(s))).length <
          g.max,
    )
  );
}
