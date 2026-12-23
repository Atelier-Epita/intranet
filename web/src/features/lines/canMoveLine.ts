import { type LinePlace, optionsOf, subtreeOf, type TreeLine } from './lineOrder';
import {
  acceptsOption,
  type CatalogueRef,
  type LineCatalogue,
  MAX_OPTION_DEPTH,
} from './useLineCatalogue';

export interface MoveCheck<L extends TreeLine> {
  catalogue: LineCatalogue;
  places: readonly LinePlace<L>[];
  refOf: (line: L) => CatalogueRef;
  /** The line stays under its parent. */
  isLocked?: (line: L) => boolean;
}

/** Whether `line` may be put in `parent` (`undefined`: among the root lines). */
export function canMoveLine<L extends TreeLine>(
  { catalogue, places, refOf, isLocked }: MoveCheck<L>,
  line: L,
  parent: L | undefined,
): boolean {
  if (line.parent === parent?.key) return true;
  // Root lines and options do not turn into each other: their quantities mean different things.
  if (!parent || !line.parent || isLocked?.(line)) return false;
  const lines = places.map((p) => p.line);
  const depths = new Map(places.map((p) => [p.line.key, p.path.length - 1]));
  const depth = (key: string) => depths.get(key) ?? 0;
  const height = Math.max(...[...subtreeOf(lines, line.key)].map(depth)) - depth(line.key);
  return (
    depth(parent.key) + 1 + height <= MAX_OPTION_DEPTH &&
    acceptsOption(catalogue, refOf(parent), refOf(line), optionsOf(lines, parent.key).map(refOf))
  );
}
