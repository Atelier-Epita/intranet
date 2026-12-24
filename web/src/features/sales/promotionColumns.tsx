import { useTranslation } from 'react-i18next';
import type { Promotion } from '../../api/salesTypes';
import type { Column } from '../../components/data-table/DataTable';
import { StatusBadge } from '../../components/StatusBadge';
import { formatDate } from '../../lib/dates';
import { formatMoney, formatRate } from '../../lib/money';

/** Human value of a promotion ("10 %" or "5,00 €"). */
export function promotionValue(p: Pick<Promotion, 'kind' | 'value'>, lang: string): string {
  return p.kind === 'percent' ? formatRate(p.value, lang) : formatMoney(p.value, lang);
}

/** Columns of the promotion list. */
export function usePromotionColumns(): Column<Promotion>[] {
  const { t, i18n } = useTranslation();
  return [
    {
      id: 'name',
      sortable: true,
      header: t('sales.promotions.fields.name'),
      isRowHeader: true,
      cell: (p) => (
        <span className="flex flex-col">
          <span className="block max-w-[max(12rem,30cqi)] truncate font-medium">{p.name}</span>
          {p.code && <code className="text-tertiary text-xs">{p.code}</code>}
        </span>
      ),
    },
    {
      id: 'value',
      header: t('sales.promotions.fields.value'),
      cell: (p) => promotionValue(p, i18n.language),
    },
    {
      id: 'scope',
      sortable: true,
      header: t('sales.promotions.fields.scope'),
      hideBelow: 'md',
      cell: (p) => t(`sales.promotions.scopes.${p.scope}`),
    },
    {
      id: 'period',
      header: t('sales.promotions.fields.period'),
      hideBelow: 'lg',
      cell: (p) =>
        p.starts_on || p.ends_on
          ? t('sales.promotions.period', {
              from: p.starts_on ? formatDate(p.starts_on, i18n.language) : '…',
              to: p.ends_on ? formatDate(p.ends_on, i18n.language) : '…',
            })
          : t('sales.promotions.always'),
    },
    {
      id: 'stacking',
      sortable: true,
      header: t('sales.promotions.fields.stacking'),
      hideBelow: 'lg',
      cell: (p) => t(`sales.promotions.stackings.${p.stacking}`),
    },
    {
      id: 'status',
      sortable: true,
      header: t('sales.promotions.fields.active'),
      hideBelow: 'sm',
      cell: (p) => (
        <StatusBadge tone={p.active ? 'success' : 'gray'}>
          {t(p.active ? 'sales.promotions.active' : 'sales.promotions.inactive')}
        </StatusBadge>
      ),
    },
  ];
}
