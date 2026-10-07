import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listInvoices } from '../../api/finance';
import { listExpenses, listPurchases } from '../../api/financeOps';
import type { AllocationKind } from '../../api/financeOpsTypes';
import { formatMoney } from '../../lib/money';
import { useDebouncedValue } from '../../lib/useDebouncedValue';
import styles from './Finance.module.css';
import { amountDue, financeKeys } from './queries';

/** Documents fetched per search. */
export const CANDIDATE_LIMIT = 20;

export interface Candidate {
  id: string;
  label: string;
  due_cents: number;
}

/**
 * Documents of a site that can take a payment: unpaid invoices, invoiced purchases (both searched
 * server side with q), approved claims.
 */
export async function loadCandidates(
  kind: AllocationKind,
  site: string,
  q = '',
  signal?: AbortSignal,
): Promise<Candidate[]> {
  const search = q || undefined;
  if (kind === 'invoice') {
    const page = await listInvoices(
      {
        site,
        status: 'emise,partiellement_payee',
        kind: 'facture',
        q: search,
        limit: CANDIDATE_LIMIT,
      },
      signal,
    );
    return page.items.map((i) => ({
      id: i.id,
      label: `${i.number ?? i.id} ${i.subject ?? ''}`,
      due_cents: amountDue(i),
    }));
  }
  if (kind === 'purchase') {
    const page = await listPurchases(
      { site, status: 'facturee', q: search, limit: CANDIDATE_LIMIT },
      signal,
    );
    return page.items.map((p) => ({
      id: p.id,
      label: `${p.title} ${p.supplier_invoice_ref ?? ''}`,
      due_cents: (p.totals?.gross_cents ?? 0) - (p.paid_cents ?? 0),
    }));
  }
  const page = await listExpenses({ site, status: 'approuvee', limit: CANDIDATE_LIMIT }, signal);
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

/** Search (invoices, purchases) and select of the documents a payment can settle. */
export function DocumentChoice({ kind, site, value, onChange, ...a11y }: DocumentChoiceProps) {
  const { t, i18n } = useTranslation();
  const [text, setText] = useState('');
  const q = useDebouncedValue(text.trim(), 300);
  const searchable = kind !== 'expense';
  const query = useQuery({
    queryKey: [...financeKeys.list('candidates'), kind, site, searchable ? q : ''],
    queryFn: ({ signal }) => loadCandidates(kind, site, searchable ? q : '', signal),
    enabled: Boolean(site),
    placeholderData: keepPreviousData,
  });
  const items = query.data ?? [];
  const known = items.some((c) => c.id === value);
  return (
    <div className={styles.stack}>
      {searchable && (
        <input
          type="search"
          className="input"
          aria-label={t('finance.payments.searchDocument')}
          placeholder={t('finance.payments.searchPlaceholder')}
          value={text}
          onChange={(e) => setText(e.target.value)}
        />
      )}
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
    </div>
  );
}
