import { useTranslation } from 'react-i18next';
import { importProducts } from '../../api/sales';
import type { SalesImportReport } from '../../api/salesTypes';
import { Notice } from '../../components/Notice';
import { CsvImportModal } from '../common/CsvImportModal';
import { salesKeys } from './access';

/** Columns of the product CSV (`id` is export-only: rows are matched on `sku`). */
const COLUMNS = [
  'sku',
  'name',
  'price',
  'kind',
  'unit',
  'vat_rate',
  'cost_price',
  'cost_vat_rate',
  'category',
  'active',
  'description',
  'supplier_id',
  'supplier_ref',
  'supplier_url',
  'inventory_item_id',
  'attributes',
];

/** Product CSV import (`?modal=import`). */
export function ProductImportModal() {
  const { t } = useTranslation();
  return (
    <CsvImportModal
      texts="sales"
      run={importProducts}
      invalidate={salesKeys.all}
      columns={COLUMNS}
      notes={<p>{t('sales.import.formatNotes')}</p>}
      done={(report) => <ImportDone lines={report.lines ?? []} />}
    />
  );
}

function ImportDone({ lines }: { lines: NonNullable<SalesImportReport['lines']> }) {
  const { t } = useTranslation();
  const failed = lines.filter((l) => l.error);
  const created = lines.filter((l) => l.status === 'created').length;
  return (
    <Notice tone={failed.length > 0 ? 'warning' : 'success'} role="status">
      {t('sales.import.done', { count: created, updated: lines.length - created - failed.length })}
      {failed.length > 0 && (
        <ul className="mt-1 list-disc pl-5">
          {failed.map((l) => (
            <li key={l.line}>
              {t('sales.import.lineFailed', {
                line: l.line,
                reason: t(`problem.${l.error}` as 'problem.generic', {
                  defaultValue: t('problem.generic'),
                }),
              })}
            </li>
          ))}
        </ul>
      )}
    </Notice>
  );
}
