import { Button } from '@ui/base/buttons/button';
import type { TFunction } from 'i18next';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import {
  confirmMatch,
  ignoreMatch,
  listMatchTransactions,
  reclassifyPage,
  setMatchCategory,
} from '../../api/financeOps';
import {
  MATCH_STATUSES,
  type MatchStatus,
  type MatchSuggestion,
  type MatchTransaction,
} from '../../api/financeOpsTypes';
import { type Column, DataTable, type RowAction } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { FilterBar } from '../../components/FilterBar';
import { useActionDialog } from '../../components/overlay/useActionDialog';
import { StatusBadge } from '../../components/StatusBadge';
import { toast } from '../../components/toast';
import { formatDate } from '../../lib/dates';
import { usePagedList } from '../../lib/usePagedList';
import { useUrlFilter, useUrlSort } from '../../lib/useUrlFilters';
import { FilterSelect } from '../common/FilterSelect';
import { CategoryFormModal, CategoryPickerModal, useCategories } from './CategoryModals';
import { financeKeys } from './queries';
import { FinanceStatus, Money } from './ui';

/** Readable matching criteria of a suggestion (`amount+number` → "amount + number"). */
function reasonLabel(reason: string, t: TFunction): string {
  return reason
    .split('+')
    .map((p) =>
      t(`finance.payments.reasons.${p}` as 'finance.payments.reasons.amount', { defaultValue: p }),
    )
    .join(' + ');
}

/** Confidence label of a suggestion score (0–100). */
export function confidence(score: number): 'high' | 'medium' | 'low' {
  if (score >= 80) return 'high';
  if (score >= 50) return 'medium';
  return 'low';
}

const TONES = { high: 'success', medium: 'warning', low: 'gray' } as const;

/** Bank transactions to reconcile, with match suggestions to confirm or ignore. */
export function MatchList({ site }: { site: string }) {
  const { t, i18n } = useTranslation();
  const dialog = useActionDialog();
  const [status, setStatus] = useUrlFilter('status', 'suggested');
  const sort = useUrlSort('-date');
  const [picking, setPicking] = useState<MatchTransaction | null>(null);
  const [creating, setCreating] = useState(false);
  const categories = useCategories(site);
  const known = categories.data?.items ?? [];
  const list = usePagedList(
    financeKeys.list('matches'),
    {
      site,
      status: status === 'review' ? undefined : (status as MatchStatus),
      review: status === 'review' ? ('pending' as const) : undefined,
      sort: sort.order,
    },
    listMatchTransactions,
  );
  const open = (tx: MatchTransaction) => tx.status === 'new' || tx.status === 'suggested';

  function confirm(tx: MatchTransaction, s?: MatchSuggestion) {
    dialog.ask({
      title: t('finance.payments.confirmTitle'),
      description: s
        ? t('finance.payments.confirmSuggestion', {
            kind: t(`finance.payments.kinds.${s.kind}`),
            reference: s.reference ?? s.id,
          })
        : t('finance.payments.confirmBest'),
      confirmLabel: t('finance.payments.confirm'),
      success: t('finance.payments.recorded'),
      run: () =>
        confirmMatch(
          tx.id,
          s ? { allocations: [{ kind: s.kind, id: s.id, amount_cents: s.amount_cents }] } : {},
        ),
      invalidate: financeKeys.all,
    });
  }

  const columns: Column<MatchTransaction>[] = [
    {
      id: 'date',
      sortable: true,
      header: t('finance.fields.date'),
      isRowHeader: true,
      cell: (tx) => formatDate(tx.booking_date, i18n.language),
    },
    {
      id: 'amount',
      sortable: true,
      header: t('finance.fields.amount'),
      className: 'text-right whitespace-nowrap',
      cell: (tx) => <Money cents={tx.amount_cents} />,
    },
    {
      id: 'counterparty',
      header: t('finance.bank.counterparty'),
      hideBelow: 'md',
      cell: (tx) => (
        <span className="block max-w-56 whitespace-normal">
          {tx.counterparty || '—'}
          {tx.remittance && <span className="block text-tertiary text-xs">{tx.remittance}</span>}
        </span>
      ),
    },
    {
      id: 'status',
      header: t('finance.fields.status'),
      hideBelow: 'sm',
      cell: (tx) => (
        <span className="flex flex-col items-start gap-1 whitespace-normal">
          <FinanceStatus kind="match" status={tx.status} />
          {tx.status === 'suggested' && (
            <span className="text-tertiary text-xs">{t('finance.payments.provisionalMatch')}</span>
          )}
        </span>
      ),
    },
    {
      id: 'category',
      header: t('finance.payments.categories.column'),
      hideBelow: 'lg',
      cell: (tx) => {
        const c = known.find((k) => k.id === tx.category);
        if (!c) return t('finance.payments.categories.none');
        return (
          <span className="flex flex-col items-start gap-1 whitespace-normal">
            <span className="text-primary">{c.name}</span>
            <span className="text-tertiary text-xs">{c.group}</span>
            {!tx.category_reviewed && (
              <StatusBadge tone="warning">
                {t('finance.payments.categories.provisional')}
              </StatusBadge>
            )}
          </span>
        );
      },
    },
    {
      id: 'suggestions',
      header: t('finance.payments.suggestions'),
      cell: (tx) =>
        open(tx) && (tx.suggestions ?? []).length > 0 ? (
          <ul className="flex min-w-56 flex-col gap-2 whitespace-normal">
            {(tx.suggestions ?? []).map((s) => (
              <li key={`${s.kind}-${s.id}`} className="flex flex-wrap items-center gap-2">
                <span className="text-primary">
                  {t(`finance.payments.kinds.${s.kind}`)} {s.reference ?? s.id} —{' '}
                  <Money cents={s.amount_cents} />
                </span>
                <StatusBadge tone={TONES[confidence(s.score)]}>
                  {t(`finance.payments.confidence.${confidence(s.score)}`, { score: s.score })}
                </StatusBadge>
                {s.reason && (
                  <span className="text-tertiary text-xs">{reasonLabel(s.reason, t)}</span>
                )}
                <Button size="xs" onPress={() => confirm(tx, s)}>
                  {t('finance.payments.confirm')}
                </Button>
              </li>
            ))}
          </ul>
        ) : (
          '—'
        ),
    },
  ];

  function reclassify() {
    dialog.ask({
      title: t('finance.payments.reclassify.title'),
      description: t('finance.payments.reclassify.help'),
      confirmLabel: t('finance.payments.reclassify.action'),
      run: async () => {
        let total = 0;
        let cursor: string | undefined;
        do {
          const result = await reclassifyPage(site, cursor);
          total += result.items.length;
          cursor = result.next_cursor ?? undefined;
        } while (cursor);
        toast.success(t('finance.payments.reclassify.done', { count: total }));
      },
      invalidate: financeKeys.all,
    });
  }

  function validateCategory(tx: MatchTransaction) {
    dialog.ask({
      title: t('finance.payments.categories.validateTitle'),
      description: t('finance.payments.categories.validateHelp'),
      confirmLabel: t('finance.payments.categories.validate'),
      success: t('finance.payments.categories.validated'),
      run: () => setMatchCategory(tx.id, tx.category ?? ''),
      invalidate: financeKeys.all,
    });
  }

  const actions = (tx: MatchTransaction): RowAction[] => [
    ...(open(tx)
      ? [
          {
            id: 'confirm',
            label: t('finance.payments.confirmBestAction'),
            onAction: () => confirm(tx),
          },
          {
            id: 'ignore',
            label: t('finance.payments.ignore'),
            onAction: () =>
              dialog.ask({
                title: t('finance.payments.ignoreTitle'),
                confirmLabel: t('finance.payments.ignore'),
                success: t('finance.payments.ignored'),
                run: () => ignoreMatch(tx.id),
                invalidate: financeKeys.all,
              }),
          },
        ]
      : []),
    ...(tx.category && !tx.category_reviewed
      ? [
          {
            id: 'validate-category',
            label: t('finance.payments.categories.validate'),
            onAction: () => validateCategory(tx),
          },
        ]
      : []),
    {
      id: 'categorize',
      label: t('finance.payments.categories.categorize'),
      onAction: () => setPicking(tx),
    },
  ];

  return (
    <div className="flex flex-col gap-4">
      <FilterBar className="mb-0">
        <FilterSelect
          label={t('finance.fields.status')}
          value={status}
          onChange={setStatus}
          options={[
            { id: 'review', label: t('finance.payments.toReview') },
            ...MATCH_STATUSES.map((s) => ({ id: s, label: t(`finance.statuses.match.${s}`) })),
          ]}
        />
        <Button color="secondary" size="md" onPress={() => setCreating(true)}>
          {t('finance.payments.categories.new')}
        </Button>
        <Button color="secondary" size="md" onPress={reclassify}>
          {t('finance.payments.reclassify.action')}
        </Button>
      </FilterBar>
      <DataTable
        label={t('finance.payments.tabs.match')}
        columns={columns}
        {...list}
        {...sort.table}
        getRowId={(tx) => tx.id}
        empty={<EmptyState compact title={t('finance.payments.noTransactions')} />}
        rowActions={actions}
      />
      {picking && (
        <CategoryPickerModal tx={picking} categories={known} onClose={() => setPicking(null)} />
      )}
      {creating && (
        <CategoryFormModal
          site={site}
          groups={[...new Set(known.map((c) => c.group))]}
          onClose={() => setCreating(false)}
        />
      )}
      {dialog.element}
    </div>
  );
}
