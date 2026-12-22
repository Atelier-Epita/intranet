import { useTranslation } from 'react-i18next';
import type { Line } from '../../api/financeTypes';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { formatMoney, formatQuantity, formatRate } from '../../lib/money';

type Row = Line & { key: string };

/** Read-only lines of a document (amounts computed by the server). */
export function LinesTable({ lines }: { lines: readonly Line[] | undefined }) {
  const { t, i18n } = useTranslation();
  const lang = i18n.language;
  const rows: Row[] = (lines ?? []).map((l, i) => ({ ...l, key: String(i) }));
  const num = 'text-right tabular-nums whitespace-nowrap';
  const columns: Column<Row>[] = [
    {
      id: 'description',
      header: t('finance.lines.description'),
      isRowHeader: true,
      cell: (l) => (
        <span className="block max-w-[max(16rem,40cqi)] whitespace-normal">{l.description}</span>
      ),
    },
    {
      id: 'quantity',
      header: t('finance.lines.quantity'),
      className: num,
      cell: (l) => `${formatQuantity(l.quantity, lang)} ${l.unit ?? ''}`,
    },
    {
      id: 'price',
      header: t('finance.lines.unitPrice'),
      className: num,
      hideBelow: 'sm',
      cell: (l) => formatMoney(l.unit_price_cents, lang),
    },
    {
      id: 'vat',
      header: t('finance.lines.vat'),
      className: num,
      hideBelow: 'md',
      cell: (l) => formatRate(l.vat_rate_bp, lang),
    },
    {
      id: 'discount',
      header: t('finance.lines.discount'),
      className: num,
      hideBelow: 'md',
      cell: (l) => (l.discount_bp ? formatRate(l.discount_bp, lang) : '—'),
    },
    {
      id: 'net',
      header: t('finance.lines.net'),
      className: num,
      cell: (l) => formatMoney(l.net_cents ?? 0, lang),
    },
  ];
  return (
    <DataTable
      label={t('finance.lines.title')}
      columns={columns}
      rows={rows}
      getRowId={(l) => l.key}
      empty={<EmptyState compact title={t('finance.lines.empty')} />}
    />
  );
}
