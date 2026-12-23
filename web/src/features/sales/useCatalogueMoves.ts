import { useQueryClient } from '@tanstack/react-query';
import { ApiError } from '../../api/client';
import { arrangeCatalogue, getProduct } from '../../api/sales';
import type { Category, Product } from '../../api/salesTypes';
import { replayMoves } from '../../components/tree/model';
import { type TreeSave, useTreeMoves } from '../../components/tree/useTreeMoves';
import { salesKeys } from './access';
import {
  arrangeBatches,
  arrangeInput,
  type CatalogueEntry,
  type CatalogueNode,
  canDropInCatalogue,
  catalogueNodes,
  productNode,
} from './catalogueNodes';

/** Problems solved by reading the catalogue again, then checking the moves. */
const STALE_CODES = ['concurrent_modification', 'category_cycle', 'category_not_found'];
const LEAVE_KEYS = ['view'];

/** Problem with a message of its own when the new place breaks a rule of the tree. */
function arrangeError(err: unknown): unknown {
  if (!(err instanceof ApiError)) return err;
  const fields = Object.values(err.problem.fields ?? {});
  if (fields.includes('depth')) return new ApiError({ ...err.problem, code: 'category_depth' });
  return fields.includes('self_required')
    ? new ApiError({ ...err.problem, code: 'category_self_required' })
    : err;
}

const failure = (status: number, code: string) =>
  new ApiError({ type: 'about:blank', title: code, status, code });

/** Pending moves of the catalogue, all saved by the last request (see `arrangeBatches`). */
export function useCatalogueMoves({
  nodes,
  categories,
  products,
  loadAll,
}: {
  nodes: readonly CatalogueNode[];
  categories: readonly Category[];
  products: ReadonlyMap<string, readonly Product[]>;
  loadAll: (category: string) => Promise<Product[]>;
}) {
  const client = useQueryClient();

  /** The final tree, with every product of the receiving categories and up-to-date versions. */
  async function finalNodes({ moves, changes }: TreeSave<CatalogueEntry>) {
    const changed = changes.filter((c) => c.node.data.kind === 'product');
    const receivers = [...new Set(changed.flatMap((c) => c.to ?? []))];
    const complete = new Map(products);
    const lists = await Promise.all(receivers.map(loadAll));
    for (const [i, id] of receivers.entries()) complete.set(id, lists[i] ?? []);
    const known = new Set([...complete.values()].flat().map((p) => p.id));
    // Products found by the search only: their category is not loaded.
    const far = changed.filter((c) => !known.has(c.node.id));
    const fresh = new Map(
      (await Promise.all(far.map((c) => getProduct(c.node.id)))).map((p) => [p.id, p]),
    );
    return replayMoves(catalogueNodes(categories, complete, ''), moves).map((node) => {
      const product = fresh.get(node.id);
      return product && node.parentId ? productNode(product, node.parentId) : node;
    });
  }

  return useTreeMoves<CatalogueEntry>({
    nodes,
    canDrop: canDropInCatalogue,
    leaveKeys: LEAVE_KEYS,
    save: async (pending) => {
      let sent = 0;
      try {
        const input = arrangeInput(await finalNodes(pending), pending.changes);
        const batches = arrangeBatches(input, new Set(pending.changes.map((c) => c.node.id)));
        if (!batches) throw failure(422, 'too_many_moves');
        for (const batch of batches) {
          await arrangeCatalogue(batch);
          sent++;
        }
      } catch (err) {
        if (sent > 0) {
          // The versions of the siblings already renumbered have changed.
          await client.invalidateQueries({ queryKey: salesKeys.all });
          const isRefusal = err instanceof ApiError && err.status >= 400 && err.status < 500;
          throw isRefusal ? arrangeError(err) : failure(503, 'arrange_interrupted');
        }
        if (err instanceof ApiError && STALE_CODES.includes(err.code ?? '')) {
          await client.invalidateQueries({ queryKey: salesKeys.all });
        }
        throw arrangeError(err);
      }
      await client.invalidateQueries({ queryKey: salesKeys.all });
    },
  });
}
