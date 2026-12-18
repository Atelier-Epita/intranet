import type { StatusTone } from '../../components/StatusBadge';
import { formatMoney } from '../../lib/money';
import type { HoverContext, HoverSummary } from './types';

const TONES: Record<StatusTone, readonly string[]> = {
  success: [
    'paid',
    'accepted',
    'delivered',
    'available',
    'returned',
    'approved',
    'received',
    'ready',
  ],
  error: ['cancelled', 'rejected', 'lost', 'out_of_service', 'expired', 'error', 'refused'],
  warning: [
    'pending_approval',
    'awaiting_signature',
    'submitted',
    'in_maintenance',
    'partially_paid',
    'partially_returned',
  ],
  brand: ['in_progress', 'in_production', 'confirmed', 'sent', 'issued', 'checked_out', 'ordered'],
  blue: ['quoted', 'borrowed'],
  gray: [],
};

/** Badge tone of a lifecycle status (gray when unknown). */
export function toneOf(status: string): StatusTone {
  const found = (Object.keys(TONES) as StatusTone[]).find((tone) => TONES[tone].includes(status));
  return found ?? 'gray';
}

/** Status badge of a summary; `prefix` is the i18n path of the module's status labels. */
export function statusOf(
  ctx: HoverContext,
  prefix: string,
  status: string,
): HoverSummary['status'] {
  return { label: ctx.t(`${prefix}.${status}`), tone: toneOf(status) };
}

/** Money in cents, localized. */
export const money = (ctx: HoverContext, cents: number | undefined) =>
  cents === undefined ? undefined : formatMoney(cents, ctx.lang);

/** Medium date of an ISO instant or day. */
export const day = (ctx: HoverContext, iso: string | undefined) =>
  iso
    ? new Intl.DateTimeFormat(ctx.lang, { dateStyle: 'medium' }).format(new Date(iso))
    : undefined;

/** Drops the facts without a value and keeps at most three. */
export function facts(...pairs: [string, string | undefined | null][]): HoverSummary['facts'] {
  return pairs.filter((p): p is [string, string] => Boolean(p[1])).slice(0, 3);
}
