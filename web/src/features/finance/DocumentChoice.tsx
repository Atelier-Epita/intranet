import { useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { listInvoices } from '../../api/finance';
import { listExpenses, listPurchases } from '../../api/financeOps';
import type { AllocationKind } from '../../api/financeOpsTypes';
import { formatMoney } from '../../lib/money';
import { amountDue, financeKeys } from './queries';

export interface Candidate {
  id: string;
  label: string;
  due_cents: number;
}

/** Documents of a site that can take a payment: unpaid invoices, invoiced purchases, approved claims. */
export async function loadCandidates(
  kind: AllocationKind,
  site: string,
  signal?: AbortSignal,
): Promise<Candidate[]> {
  if (kind === 'invoice') {
    const pages = await Promise.all(
      (['emise', 'partiellement_payee'] as const).map((status) =>
        listInvoices({ site, status, kind: 'facture', limit: 100 }, signal),
      ),
    );
    return pages
      .flatMap((p) => p.items)
      .map((i) => ({
        id: i.id,
        label: `${i.number ?? i.id} ${i.subject ?? ''}`,
        due_cents: amountDue(i),
      }));
  }
  if (kind === 'purchase') {
    const page = await listPurchases({ site, status: 'facturee', limit: 100 }, signal);
    return page.items.map((p) => ({
      id: p.id,
      label: `${p.title} ${p.supplier_invoice_ref ?? ''}`,
      due_cents: (p.totals?.gross_cents ?? 0) - (p.paid_cents ?? 0),
    }));
  }
  const page = await listExpenses({ site, status: 'approuvee', limit: 100 }, signal);
  return page.items.map((e) => ({
    id: e.id,
    label: e.title,
    due_cents: e.amount_cents - (e.paid_cents ?? 0),
  }));
}

export interface DocumentChoiceProps {
  kind: AllocationKind;
  site: string;
  value: string;
  onChange: (id: string, candidate?: Candidate) => void;
  id: string;
  'aria-invalid'?: boolean;
  'aria-describedby'?: string;
}

/** Select of the documents a payment can settle. */
export function DocumentChoice({ kind, site, value, onChange, ...a11y }: DocumentChoiceProps) {
  const { t, i18n } = useTranslation();
  const query = useQuery({
    queryKey: [...financeKeys.list('candidates'), kind, site],
    queryFn: ({ signal }) => loadCandidates(kind, site, signal),
    enabled: Boolean(site),
  });
  const items = query.data ?? [];
  const known = items.some((c) => c.id === value);
  return (
    <select
      {...a11y}
      className="input"
      value={value}
      onChange={(e) =>
        onChange(
          e.target.value,
          items.find((c) => c.id === e.target.value),
        )
      }
    >
      <option value="">{query.isPending && site ? t('common.loading') : '—'}</option>
      {value && !known && <option value={value}>{value}</option>}
      {items.map((c) => (
        <option key={c.id} value={c.id}>
          {c.label} ({formatMoney(c.due_cents, i18n.language)})
        </option>
      ))}
    </select>
  );
}
