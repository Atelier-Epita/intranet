import type { ArrangeInput, Category, Product } from '../../api/salesTypes';
import {
  heightOf,
  indexTree,
  pathOf,
  type TreeChange,
  type TreeIndex,
  type TreeNode,
} from '../../components/tree/model';
import { categoryPlaces, compareCategories, MAX_CATEGORY_DEPTH } from './categoryTree';

/** Entries the API moves at once. */
const MAX_MOVES = 500;

/** ID of the node holding the products without a category (also the value of the API filter). */
export const UNCATEGORISED = 'none';

export type CatalogueEntry =
  | { kind: 'category'; category: Category }
  | { kind: 'product'; product: Product }
  | { kind: 'none' };

export type CatalogueNode = TreeNode<CatalogueEntry>;

export const productNode = (product: Product, parentId: string): CatalogueNode => ({
  id: product.id,
  parentId,
  label: product.name,
  data: { kind: 'product', product },
  group: 1,
});

/** Tree of the catalogue: categories, the known products of each, then the uncategorised ones. */
export function catalogueNodes(
  categories: readonly Category[],
  products: ReadonlyMap<string, readonly Product[]>,
  uncategorised: string,
): CatalogueNode[] {
  const ids = new Set(categories.map((c) => c.id));
  const nodes: CatalogueNode[] = categoryPlaces(categories).map(({ category }) => ({
    id: category.id,
    parentId: ids.has(category.parent_id) ? category.parent_id : null,
    label: category.name,
    data: { kind: 'category', category },
    isBranch: true,
  }));
  nodes.push({
    id: UNCATEGORISED,
    parentId: null,
    label: uncategorised,
    data: { kind: 'none' },
    isBranch: true,
    canMove: false,
    group: 2,
  });
  for (const [parent, list] of products) {
    for (const product of list) nodes.push(productNode(product, parent));
  }
  return nodes;
}

const isCategory = (node: CatalogueNode) => node.data.kind === 'category';

/** Products go in a category or out of any; categories at the root or in another, 6 levels deep. */
export function canDropInCatalogue(
  node: CatalogueNode,
  parent: CatalogueNode | null,
  tree: TreeIndex<CatalogueEntry>,
): boolean {
  if (!isCategory(node)) return parent !== null && parent.data.kind !== 'product';
  if (parent === null) return true;
  if (!isCategory(parent)) return false;
  const height = heightOf(tree.children, node.id, isCategory);
  return pathOf(tree.byId, parent.id).length + height <= MAX_CATEGORY_DEPTH;
}

const positionOf = ({ data }: CatalogueNode) => {
  if (data.kind === 'category') return data.category.position ?? 0;
  return data.kind === 'product' ? (data.product.position ?? 0) : 0;
};

/** Order of two siblings having the same position. */
function isTieOrdered(a: CatalogueNode, b: CatalogueNode): boolean {
  if (a.data.kind === 'category' && b.data.kind === 'category') {
    const at = { position: 0 };
    return compareCategories({ ...a.data.category, ...at }, { ...b.data.category, ...at }) < 0;
  }
  return a.id < b.id;
}

/**
 * Moves to send: the changed nodes and the siblings whose position has to follow. `nodes` is the
 * final tree, with every product of the categories that receive one.
 */
export function arrangeInput(
  nodes: readonly CatalogueNode[],
  changes: readonly TreeChange<CatalogueEntry>[],
): ArrangeInput {
  const input: ArrangeInput = { categories: [], products: [] };
  const moved = new Set(changes.map((c) => c.node.id));
  const { children } = indexTree(nodes);
  const places = new Map(
    changes.map((c) => [
      `${c.to}/${c.node.group ?? 0}`,
      { parent: c.to, group: c.node.group ?? 0 },
    ]),
  );
  for (const { parent, group } of places.values()) {
    let last: { node: CatalogueNode; position: number } | undefined;
    for (const node of children.get(parent) ?? []) {
      if ((node.group ?? 0) !== group) continue;
      const was = positionOf(node);
      const fits =
        !last || was > last.position || (was === last.position && isTieOrdered(last.node, node));
      let position = was;
      if (moved.has(node.id) || !fits) position = last ? last.position + 1 : 0;
      last = { node, position };
      if (!moved.has(node.id) && position === was) continue;
      if (node.data.kind === 'category') {
        const { id, version } = node.data.category;
        input.categories.push({ id, version, parent_id: parent ?? '', position });
      } else if (node.data.kind === 'product') {
        const { id, version } = node.data.product;
        const category_id = parent === UNCATEGORISED || parent === null ? '' : parent;
        input.products.push({ id, version, category_id, position });
      }
    }
  }
  return input;
}

/**
 * Splits an input over the limit of the API. The first requests only push the following siblings
 * further, the last ones first, which keeps their order; the last request holds every asked move.
 * An interruption thus leaves the moves all undone. `undefined`: too many moves for one request.
 */
export function arrangeBatches(
  { categories, products }: ArrangeInput,
  moved: ReadonlySet<string>,
  max = MAX_MOVES,
): ArrangeInput[] | undefined {
  const all = [...categories, ...products];
  const asked = all.filter((e) => moved.has(e.id));
  if (asked.length > max) return undefined;
  const pushed = all.filter((e) => !moved.has(e.id));
  const batches: (typeof all)[] = [];
  while (pushed.length + asked.length > max) batches.push(pushed.splice(-max));
  batches.push([...pushed, ...asked]);
  return batches.map((batch) => {
    const ids = new Set(batch.map((e) => e.id));
    return {
      categories: categories.filter((c) => ids.has(c.id)),
      products: products.filter((p) => ids.has(p.id)),
    };
  });
}
