import type {
  Allocation,
  AllocationKind,
  PaymentInput,
  PaymentMethod,
} from '../../api/financeOpsTypes';
import { centsToInput, parseMoney } from '../../lib/money';
import { today } from './queries';

export interface AllocationRow {
  key: string;
  kind: AllocationKind;
  id: string;
  amount: string;
}

export interface PaymentValues {
  date: string;
  method: PaymentMethod;
  incoming: boolean;
  amount: string;
  fees: string;
  reference: string;
  allocations: AllocationRow[];
}

let seq = 0;

/** A new allocation row. */
export function allocationRow(a?: Partial<Allocation>, lang = 'fr'): AllocationRow {
  return {
    key: `alloc-${++seq}`,
    kind: a?.kind ?? 'invoice',
    id: a?.id ?? '',
    amount: a?.amount_cents ? centsToInput(a.amount_cents, lang) : '',
  };
}

/** Initial values, optionally settling one document. */
export function paymentValues(
  options: { allocation?: Allocation; incoming?: boolean; method?: PaymentMethod } = {},
  lang = 'fr',
): PaymentValues {
  const a = options.allocation;
  return {
    date: today(),
    method: options.method ?? 'transfer',
    incoming: options.incoming ?? (a ? a.kind === 'invoice' : true),
    amount: a ? centsToInput(a.amount_cents, lang) : '',
    fees: '',
    reference: '',
    allocations: [allocationRow(a, lang)],
  };
}

/** Single-document payment: the allocation follows the amount plus the fees. */
export function withSingleAllocation(v: PaymentValues, lang = 'fr'): PaymentValues {
  const [first] = v.allocations;
  const amount = parseMoney(v.amount);
  const fees = v.incoming && v.fees.trim() ? parseMoney(v.fees) : 0;
  if (!first || amount === undefined || fees === undefined) return v;
  return { ...v, allocations: [{ ...first, amount: centsToInput(amount + fees, lang) }] };
}

/** Validates the values: allocations must add up to the amount plus the fees (incoming). */
export function paymentInput(
  site: string,
  v: PaymentValues,
): { input?: PaymentInput; errors: Record<string, string> } {
  const errors: Record<string, string> = {};
  const amount = parseMoney(v.amount);
  const fees = v.incoming && v.fees.trim() ? parseMoney(v.fees) : 0;
  if (!site) errors.site_id = 'required';
  if (!/^\d{4}-\d{2}-\d{2}$/.test(v.date)) errors.date = 'datetime';
  if (!amount) errors.amount_cents = 'amount';
  if (fees === undefined) errors.fees_cents = 'amount';
  const allocations: Allocation[] = v.allocations.map((a, i) => {
    const cents = parseMoney(a.amount);
    if (!a.id.trim()) errors[`allocations[${i}].id`] = 'required';
    if (!cents) errors[`allocations[${i}].amount_cents`] = 'amount';
    return { kind: a.kind, id: a.id.trim(), amount_cents: cents ?? 0 };
  });
  if (allocations.length === 0) errors.allocations = 'required';
  const total = allocations.reduce((s, a) => s + a.amount_cents, 0);
  if (amount && fees !== undefined && Object.keys(errors).length === 0) {
    if (total !== amount + fees) errors.allocations = 'allocation_sum';
  }
  if (Object.keys(errors).length > 0 || !amount) return { errors };
  return {
    errors,
    input: {
      site_id: site,
      date: v.date,
      method: v.method,
      incoming: v.incoming,
      amount_cents: amount,
      fees_cents: v.incoming ? fees : undefined,
      reference: v.reference.trim() || undefined,
      allocations,
    },
  };
}
