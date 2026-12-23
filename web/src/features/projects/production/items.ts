import type {
  ItemStatus,
  ProductionItem,
  TaskStatus,
  WaitingReason,
} from '../../../api/projectProductionTypes';
import type { StatusTone } from '../../../components/StatusBadge';

/** Statuses set by hand; a failure is reported, and a cancellation comes from the order. */
export const SETTABLE = ['todo', 'in_progress', 'waiting', 'done'] as const;
export type SettableStatus = (typeof SETTABLE)[number];

/** Limits of the API. */
export const MAX_STATUS_ITEMS = 1000;
export const MAX_LABELS = 200;
export const MAX_GROUP = 200;

export const ITEM_TONES: Record<ItemStatus, StatusTone> = {
  todo: 'gray',
  waiting: 'warning',
  in_progress: 'blue',
  done: 'success',
  failed: 'error',
  cancelled: 'gray',
};

export const TASK_TONES: Record<TaskStatus, StatusTone> = {
  todo: 'gray',
  in_progress: 'blue',
  done: 'success',
  skipped: 'warning',
  failed: 'error',
};

/** "Name 2/20" for a unit among others, the plain name otherwise. */
export function itemTitle(item: Pick<ProductionItem, 'name' | 'index' | 'count'>): string {
  return item.index && item.count && item.count > 1
    ? `${item.name} ${item.index}/${item.count}`
    : item.name;
}

/** Still to be made or already made: neither failed nor cancelled. */
export const isLive = (item: Pick<ProductionItem, 'status'>) =>
  item.status !== 'failed' && item.status !== 'cancelled';

/** Texts to apply, on one line. */
export const textsOf = (item: Pick<ProductionItem, 'personalization'>) =>
  (item.personalization ?? [])
    .flatMap((p) => p.text?.replace(/\s+/g, ' ').trim() || [])
    .join(' / ');

/** Number of files and images to apply. */
export const fileCount = (item: Pick<ProductionItem, 'personalization'>) =>
  (item.personalization ?? []).reduce((n, p) => n + (p.files?.length ?? 0), 0);

/** Every option under an item, in depth. */
export function allOptions(item: ProductionItem): ProductionItem[] {
  return (item.options ?? []).flatMap((o) => [o, ...allOptions(o)]);
}

/** Live options done, and their number. */
export function optionProgress(item: ProductionItem) {
  const live = allOptions(item).filter(isLive);
  return { total: live.length, done: live.filter((o) => o.status === 'done').length };
}

/**
 * Current items first, then the ones out of the way: cancelled, or failed and replaced by another
 * one of the list or no longer asked for. Another failure nothing replaces stays in place, as something is missing.
 */
export function splitPast(items: readonly ProductionItem[]) {
  const replaced = new Set(items.flatMap((i) => i.replaces_id ?? []));
  const isPast = (i: ProductionItem) =>
    i.status === 'cancelled' ||
    (i.status === 'failed' && (i.surplus === true || replaced.has(i.id)));
  return { current: items.filter((i) => !isPast(i)), past: items.filter(isPast) };
}

/** Status change of a menu entry. */
export interface StatusChoice {
  status: SettableStatus;
  waiting_reason?: WaitingReason;
  waiting_note?: string;
  include_options: boolean;
}

/** What a dialog or a bulk action is about, kept in the URL as `on`. */
export type Target =
  | { kind: 'item' | 'line'; id: string }
  | { kind: 'all' }
  | { kind: 'selection' };

/** Reads `item:<id>`, `line:<id>` or `all`; anything else is the current selection. */
export function parseTarget(on: string | undefined): Target {
  if (on === 'all') return { kind: 'all' };
  const [kind, id] = (on ?? '').split(':');
  if ((kind === 'item' || kind === 'line') && id) return { kind, id };
  return { kind: 'selection' };
}

/** Cuts a list in parts of at most `size`. */
export function chunk<T>(list: readonly T[], size: number): T[][] {
  const out: T[][] = [];
  for (let i = 0; i < list.length; i += size) out.push(list.slice(i, i + size));
  return out;
}
