import { useMutation, useQueryClient } from '@tanstack/react-query';
import { type FormEvent, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { importInventoryCsv } from '../../api/inventory';
import type { CsvDataset, InventoryImportReport } from '../../api/inventoryTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { InfoBubble } from '../../components/InfoBubble';
import { inventoryKeys } from './queries';

const MAX_BYTES = 5 * 1024 * 1024;
const ITEM_COLUMNS = [
  'name',
  'site',
  'kind',
  'description',
  'category',
  'brand',
  'model',
  'serial',
  'location',
  'status',
  'project_id',
  'tags',
  'supplier',
  'purchase_price',
  'purchase_date',
  'custom_fields',
  'required_training_type_ids',
];

/** Columns of each import format (`services/inventory/openapi.yaml`); `*` marks required ones. */
export const IMPORT_COLUMNS: Record<CsvDataset, string[]> = {
  items: ITEM_COLUMNS.map((c) => (c === 'name' || c === 'site' ? `${c}*` : c)),
  consumables: [
    ...ITEM_COLUMNS.filter(
      (c) => !['kind', 'status', 'required_training_type_ids'].includes(c),
    ).map((c) => (c === 'name' || c === 'site' ? `${c}*` : c)),
    'unit*',
    'quantity',
    'low_stock_threshold',
    'unit_cost',
  ],
  locations: ['site*', 'path*', 'type*', 'description'],
};

/** CSV import of items, consumables or locations: a dry run first, then the import. */
export function InventoryImportPanel({ onClose }: { onClose: () => void }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const id = useId();
  const [dataset, setDataset] = useState<CsvDataset>('items');
  const [file, setFile] = useState<File | null>(null);
  const [report, setReport] = useState<InventoryImportReport | null>(null);
  const tooLarge = Boolean(file && file.size > MAX_BYTES);

  const mutation = useMutation({
    mutationFn: ({ dryRun }: { dryRun: boolean }) =>
      importInventoryCsv(dataset, file as File, dryRun),
    onSuccess: (res) => {
      setReport(res);
      if (!res.dry_run) void client.invalidateQueries({ queryKey: inventoryKeys.all });
    },
  });

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    if (file && !tooLarge) mutation.mutate({ dryRun: true });
  }

  const errors = report?.errors ?? [];
  const canImport = report?.dry_run && errors.length === 0 && report.valid > 0;
  return (
    <section className="section" aria-labelledby={`${id}-title`}>
      <h2 id={`${id}-title`}>{t('inventory.import.title')}</h2>
      <form onSubmit={onSubmit}>
        <div className="field">
          <label htmlFor={`${id}-dataset`}>{t('inventory.import.dataset')}</label>
          <select
            id={`${id}-dataset`}
            className="input"
            value={dataset}
            onChange={(e) => {
              setDataset(e.target.value as CsvDataset);
              setReport(null);
            }}
          >
            {(['items', 'consumables', 'locations'] as const).map((d) => (
              <option key={d} value={d}>
                {t(`inventory.import.datasets.${d}`)}
              </option>
            ))}
          </select>
        </div>
        <InfoBubble label={t('inventory.import.formatLabel')}>
          <p>{t('inventory.import.formatIntro')}</p>
          <p>
            {t('inventory.import.columnsLabel')}{' '}
            {IMPORT_COLUMNS[dataset].map((c, i) => (
              <span key={c}>
                {i > 0 && ', '}
                <code>{c}</code>
              </span>
            ))}
          </p>
          <p>{t(`inventory.import.notes.${dataset}`)}</p>
          <p>{t('inventory.import.formatOutro')}</p>
        </InfoBubble>
        <div className="field">
          <label htmlFor={`${id}-file`}>{t('inventory.import.file')}</label>
          <input
            id={`${id}-file`}
            type="file"
            accept=".csv,text/csv"
            required
            aria-invalid={tooLarge || undefined}
            aria-describedby={tooLarge ? `${id}-file-error` : undefined}
            onChange={(e) => {
              setFile(e.target.files?.[0] ?? null);
              setReport(null);
            }}
          />
          {tooLarge && (
            <span id={`${id}-file-error`} className="field-error">
              {t('inventory.import.tooLarge')}
            </span>
          )}
        </div>
        <div className="actions">
          <button type="submit" className="button" disabled={!file || mutation.isPending}>
            {t('inventory.import.validate')}
          </button>
          {canImport && (
            <button
              type="button"
              className="button button-primary"
              disabled={mutation.isPending}
              onClick={() => mutation.mutate({ dryRun: false })}
            >
              {t('inventory.import.run', { count: report.valid })}
            </button>
          )}
          <button type="button" className="button" onClick={onClose}>
            {t('common.close')}
          </button>
        </div>
      </form>
      {mutation.isError && <ProblemAlert error={mutation.error} />}
      {report && <ImportResult report={report} />}
    </section>
  );
}

function ImportResult({ report }: { report: InventoryImportReport }) {
  const { t } = useTranslation();
  const errors = [...(report.errors ?? [])].sort((a, b) => a.line - b.line);
  if (errors.length > 0) {
    return (
      <div className="alert" role="alert">
        <p>{t('inventory.import.invalid', { count: errors.length })}</p>
        <ul>
          {errors.map((e) => (
            <li key={`${e.line}-${e.column ?? ''}-${e.message}`}>
              {t('inventory.import.lineError', { line: e.line, column: e.column || '—' })}{' '}
              {t(`validation.${e.message}`, { defaultValue: e.message })}
            </li>
          ))}
        </ul>
      </div>
    );
  }
  if (report.dry_run) {
    return (
      <p className="success" role="status">
        {t('inventory.import.dryRunOk', { count: report.valid })}
      </p>
    );
  }
  const lines = report.lines ?? [];
  const created = lines.filter((l) => l.status === 'created').length;
  return (
    <p className="success" role="status">
      {t('inventory.import.done', { count: created, existing: lines.length - created })}
    </p>
  );
}
