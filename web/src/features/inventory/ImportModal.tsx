import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { importInventoryCsv } from '../../api/inventory';
import type { CsvDataset, InventoryImportReport } from '../../api/inventoryTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { DataTable } from '../../components/data-table/DataTable';
import { FileUpload } from '../../components/form/FileUpload';
import { SelectField } from '../../components/form/fields';
import { InfoBubble } from '../../components/InfoBubble';
import { Notice } from '../../components/Notice';
import { AppModal } from '../../components/overlay/AppModal';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { toast } from '../../components/toast';
import { IMPORT_COLUMNS, MAX_IMPORT_BYTES } from './importColumns';
import { InventoryOverlays, inventoryKeys } from './queries';

const DATASETS: CsvDataset[] = ['items', 'consumables', 'locations'];

/** CSV import wizard (`?modal=import`): format, file, dry run with line errors, then import. */
export function ImportModal() {
  const { t } = useTranslation();
  const overlay = useRouteOverlay(InventoryOverlays.import);
  const client = useQueryClient();
  const [dataset, setDataset] = useState<CsvDataset>('items');
  const [file, setFile] = useState<File | null>(null);
  const [report, setReport] = useState<InventoryImportReport | null>(null);
  const tooLarge = Boolean(file && file.size > MAX_IMPORT_BYTES);

  const mutation = useMutation({
    mutationFn: ({ dryRun }: { dryRun: boolean }) =>
      importInventoryCsv(dataset, file as File, dryRun),
    onSuccess: (res) => {
      setReport(res);
      if (!res.dry_run) {
        void client.invalidateQueries({ queryKey: inventoryKeys.all });
        toast.success(t('inventory.import.imported'));
      }
    },
  });

  function reset() {
    setFile(null);
    setReport(null);
    mutation.reset();
  }

  const errors = [...(report?.errors ?? [])].sort((a, b) => a.line - b.line);
  const canImport = report?.dry_run && errors.length === 0 && report.valid > 0;
  return (
    <AppModal
      isOpen={overlay.isOpen}
      onOpenChange={(open) => {
        if (!open) {
          reset();
          overlay.close();
        }
      }}
      title={t('inventory.import.title')}
      size="lg"
      isDismissable={false}
      footer={(close) => (
        <>
          <Button color="secondary" size="md" onPress={close}>
            {t('common.close')}
          </Button>
          <Button
            color={canImport ? 'secondary' : 'primary'}
            size="md"
            isDisabled={!file || tooLarge}
            isLoading={mutation.isPending && mutation.variables?.dryRun}
            onPress={() => mutation.mutate({ dryRun: true })}
          >
            {t('inventory.import.validate')}
          </Button>
          {canImport && (
            <Button
              size="md"
              isLoading={mutation.isPending && !mutation.variables?.dryRun}
              onPress={() => mutation.mutate({ dryRun: false })}
            >
              {t('inventory.import.run', { count: report.valid })}
            </Button>
          )}
        </>
      )}
    >
      <div className="flex flex-col gap-4">
        <SelectField
          label={t('inventory.import.dataset')}
          options={DATASETS.map((d) => ({ id: d, label: t(`inventory.import.datasets.${d}`) }))}
          value={dataset}
          onChange={(d) => {
            setDataset(d as CsvDataset);
            setReport(null);
          }}
        />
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
        <FileUpload
          label={t('inventory.import.file')}
          accept={['.csv', 'text/csv']}
          value={file}
          hint={t('inventory.import.fileHint')}
          onChange={(next) => {
            setFile(next);
            setReport(null);
          }}
        />
        {tooLarge && (
          <p role="alert" className="text-error-primary text-sm">
            {t('inventory.import.tooLarge')}
          </p>
        )}
        {mutation.isError && <ProblemAlert error={mutation.error} />}
        {report && <ImportResult report={report} errors={errors} />}
      </div>
    </AppModal>
  );
}

function ImportResult({
  report,
  errors,
}: {
  report: InventoryImportReport;
  errors: NonNullable<InventoryImportReport['errors']>;
}) {
  const { t } = useTranslation();
  if (errors.length > 0) {
    return (
      <div role="alert" className="flex flex-col gap-3">
        <p className="font-semibold text-error-primary text-sm">
          {t('inventory.import.invalid', { count: errors.length })}
        </p>
        <DataTable
          label={t('inventory.import.errorsTable')}
          rows={errors}
          getRowId={(e) => `${e.line}-${e.column ?? ''}-${e.message}`}
          columns={[
            { id: 'line', header: t('inventory.import.line'), cell: (e) => e.line },
            { id: 'column', header: t('inventory.import.column'), cell: (e) => e.column || '—' },
            {
              id: 'message',
              header: t('inventory.import.message'),
              isRowHeader: true,
              cell: (e) => t(`validation.${e.message}`, { defaultValue: e.message }),
            },
          ]}
        />
      </div>
    );
  }
  if (report.dry_run) {
    return (
      <Notice tone="success" role="status">
        {t('inventory.import.dryRunOk', { count: report.valid })}
      </Notice>
    );
  }
  const lines = report.lines ?? [];
  const created = lines.filter((l) => l.status === 'created').length;
  return (
    <Notice tone="success" role="status">
      {t('inventory.import.done', { count: created, existing: lines.length - created })}
    </Notice>
  );
}
