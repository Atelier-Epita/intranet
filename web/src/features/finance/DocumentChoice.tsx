import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listInvoices } from '../../api/finance';
import { listExpenses, listPurchases } from '../../api/financeOps';
import type { AllocationKind } from '../../api/financeOpsTypes';
import { SelectField, TextInput } from '../../components/form/fields';
import { formatMoney } from '../../lib/money';
import { useDebouncedValue } from '../../lib/useDebouncedValue';
import { amountDue, financeKeys } from './queries';

/** Documents fetched per search. */
const CANDIDATE_LIMIT = 20;

interface Candidate {
  id: string;
  label: string;
  due_cents: number;
}

/**
 * Documents of a site that can take a payment: unpaid invoices, invoiced purchases (both searched
 * server side with q), approved claims.
 */
async function loadCandidates(
  kind: AllocationKind,
  site: string,
  q = '',
  signal?: AbortSignal,
): Promise<Candidate[]> {
  if (kind === 'invoice') {
    const page = await listInvoices(
      {
        site,
        status: 'issued,partially_paid',
        kind: 'invoice',
        q,
        sort: '-date',
        limit: CANDIDATE_LIMIT,
      },
      signal,
    );
    return page.items.map((i) => ({
      id: i.id,
      label: `${i.number ?? i.id} ${i.subject ?? ''}`.trim(),
      due_cents: amountDue(i),
    }));
  }
  if (kind === 'purchase') {
    const page = await listPurchases(
      { site, status: 'invoiced', q, sort: '-date', limit: CANDIDATE_LIMIT },
      signal,
    );
    return page.items.map((p) => ({
      id: p.id,
      label: `${p.title} ${p.supplier_invoice_ref ?? ''}`.trim(),
      due_cents: (p.totals?.gross_cents ?? 0) - (p.paid_cents ?? 0),
    }));
  }
  const page = await listExpenses(
    { site, status: 'approved', sort: '-date', limit: CANDIDATE_LIMIT },
    signal,
  );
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
  label: string;
  error?: string;
}

/** Search (invoices, purchases) and choice of the document a payment settles. */
export function DocumentChoice({ kind, site, value, onChange, label, error }: DocumentChoiceProps) {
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
  const options = items.map((c) => ({
    id: c.id,
    label: `${c.label} (${formatMoney(c.due_cents, i18n.language)})`,
  }));
  if (value && !items.some((c) => c.id === value)) options.unshift({ id: value, label: value });
  return (
    <div className="flex min-w-0 flex-col gap-2">
      {searchable && (
        <TextInput
          label={t('finance.payments.searchDocument')}
          placeholder={t('finance.payments.searchPlaceholder')}
          value={text}
          onChange={setText}
        />
      )}
      <SelectField
        label={label}
        options={options}
        value={value}
        error={error}
        placeholder={query.isPending && site ? t('common.loading') : undefined}
        onChange={(id) =>
          onChange(
            id,
            items.find((c) => c.id === id),
          )
        }
      />
    </div>
  );
}
