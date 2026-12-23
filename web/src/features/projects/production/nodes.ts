import type { ProductionItem, ProductionLine } from '../../../api/projectProductionTypes';
import type { TreeNode } from '../../../components/tree/model';
import { itemTitle, splitPast } from './items';
import type { ItemSource } from './useProductionItems';

/** Row of the production tree. */
export type ProductionNode =
  | { type: 'line'; line: ProductionLine; source?: ItemSource; isOption: boolean }
  /** `host`: item an option goes on, when the row is not under it. */
  | { type: 'item'; item: ProductionItem; host?: ProductionItem; past: boolean }
  | { type: 'folder'; source: ItemSource; name: string };

export type ProductionTreeNode = TreeNode<ProductionNode>;

export const lineNodeId = (id: string) => `line:${id}`;

const hasItems = (line: ProductionLine) => line.counts.total + line.counts.failed > 0;

/** Lines by ID, with the line whose units carry the options of an option line. */
export function indexLines(lines: readonly ProductionLine[]) {
  const byId = new Map(lines.map((l) => [l.line_id, l]));
  /** Closest line above that is not an option. */
  const carrier = (line: ProductionLine): ProductionLine | undefined => {
    let current: ProductionLine | undefined = line;
    for (let depth = 0; current?.kind === 'option' && depth < 10; depth++) {
      current = byId.get(current.parent_line_id ?? '');
    }
    return current;
  };
  return { byId, carrier };
}

/** Where the items of a line are read. An option line reads the units carrying it, for their names. */
function sourceOf(line: ProductionLine, carrier?: ProductionLine): ItemSource | undefined {
  if (!hasItems(line)) return undefined;
  const from = line.kind === 'option' && carrier && hasItems(carrier) ? carrier : line;
  return { key: lineNodeId(from.line_id), filters: { line: from.line_id } };
}

/** Rows of the sold lines, as nested in the order. */
export function lineNodes(lines: readonly ProductionLine[]): ProductionTreeNode[] {
  const { byId, carrier } = indexLines(lines);
  return lines.map((line) => {
    const source = sourceOf(line, carrier(line));
    const parent = line.parent_line_id ? byId.get(line.parent_line_id) : undefined;
    return {
      id: lineNodeId(line.line_id),
      parentId: parent ? lineNodeId(parent.line_id) : null,
      label: line.name,
      data: { type: 'line', line, source, isOption: line.kind === 'option' },
      isBranch: source !== undefined,
    };
  });
}

/** Rows of items under `parentId`, each with its units and options; past ones come last. */
export function itemNodes(
  items: readonly ProductionItem[],
  parentId: string | null,
): ProductionTreeNode[] {
  const { current, past } = splitPast(items);
  const row = (item: ProductionItem, isPast: boolean): ProductionTreeNode[] => {
    // An item shows at several places: under its line, its group, and the line of the option.
    const id = parentId ? `${parentId}/${item.id}` : item.id;
    const below = [...itemNodes(item.children ?? [], id), ...itemNodes(item.options ?? [], id)];
    return [
      {
        id,
        parentId,
        label: `${itemTitle(item)} ${item.code}`,
        data: { type: 'item', item, past: isPast },
        isBranch: below.length > 0,
        // After the lines of the options.
        group: 1,
      },
      ...below,
    ];
  };
  return [...current.flatMap((i) => row(i, false)), ...past.flatMap((i) => row(i, true))];
}

/** Items made for an option line, found in the units carrying them. */
export function optionsOfLine(
  units: readonly ProductionItem[],
  line: string,
): { item: ProductionItem; host?: ProductionItem }[] {
  return units.flatMap((unit) => [
    ...(unit.options ?? []).filter((o) => o.line_id === line).map((item) => ({ item, host: unit })),
    ...optionsOfLine(unit.options ?? [], line),
  ]);
}

/** Rows of an option line: its items, named after the unit they go on. */
export function optionLineNodes(
  units: readonly ProductionItem[],
  line: string,
  parentId: string,
): ProductionTreeNode[] {
  const found = optionsOfLine(units, line);
  if (found.length === 0)
    return itemNodes(
      units.filter((u) => u.line_id === line),
      parentId,
    );
  const hosts = new Map(found.map(({ item, host }) => [item.id, host]));
  return itemNodes(
    found.map(({ item }) => item),
    parentId,
  ).map((node) =>
    node.data.type === 'item' && node.parentId === parentId
      ? { ...node, data: { ...node.data, host: hosts.get(node.data.item.id) } }
      : node,
  );
}

/** Items the current lines do not count: kept although the order dropped them. */
export function leftoverCount(lines: readonly ProductionLine[], items: number): number {
  return Math.max(0, items - lines.reduce((n, l) => n + l.counts.total, 0));
}
