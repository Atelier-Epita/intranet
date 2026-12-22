import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { importInventoryCsv } from '../../api/inventory';
import type { CsvDataset, InventoryImportReport } from '../../api/inventoryTypes';
import { SelectField } from '../../components/form/fields';
import { Notice } from '../../components/Notice';
import { CsvImportModal } from '../common/CsvImportModal';
import { IMPORT_COLUMNS } from './importColumns';
import { inventoryKeys } from './queries';

const DATASETS: CsvDataset[] = ['items', 'consumables', 'locations'];

/** CSV import of items, consumables or locations (`?modal=import`). */
export function ImportModal() {
  const { t } = useTranslation();
  const [dataset, setDataset] = useState<CsvDataset>('items');
  return (
    <CsvImportModal
      texts="inventory"
      run={(file, dryRun) => importInventoryCsv(dataset, file, dryRun)}
      invalidate={inventoryKeys.all}
      columns={IMPORT_COLUMNS[dataset]}
      notes={
        <>
          <p>{t(`inventory.import.notes.${dataset}`)}</p>
          <p>{t('inventory.import.formatOutro')}</p>
        </>
      }
      before={(clear) => (
        <SelectField
          label={t('inventory.import.dataset')}
          options={DATASETS.map((d) => ({ id: d, label: t(`inventory.import.datasets.${d}`) }))}
          value={dataset}
          onChange={(d) => {
            setDataset(d as CsvDataset);
            clear();
          }}
        />
      )}
      done={({ lines = [] }: InventoryImportReport) => {
        const created = lines.filter((l) => l.status === 'created').length;
        return (
          <Notice tone="success" role="status">
            {t('inventory.import.done', { count: created, existing: lines.length - created })}
          </Notice>
        );
      }}
    />
  );
}
