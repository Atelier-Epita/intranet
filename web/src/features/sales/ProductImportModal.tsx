import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { importProducts } from '../../api/sales';
import type { SalesImportReport } from '../../api/salesTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { DataTable } from '../../components/data-table/DataTable';
import { FileUpload } from '../../components/form/FileUpload';
import { InfoBubble } from '../../components/InfoBubble';
import { Notice } from '../../components/Notice';
import { AppModal } from '../../components/overlay/AppModal';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { toast } from '../../components/toast';
import { salesKeys } from './access';

/** Columns of the product CSV (`id` is export-only: rows are matched on `sku`). */
export const IMPORT_COLUMNS = [
  'sku',
  'name',
  'price',
  'kind',
  'unit',
  'vat_rate',
  'cost_price',
  'category',
  'active',
  'description',
  'supplier_id',
  'supplier_ref',
  'inventory_item_id',
  'attributes',
] as const;

export const MAX_IMPORT_BYTES = 5 * 1024 * 1024;

/** Product CSV import (`?modal=import`): file, dry run with line errors, then import. */
export function ProductImportModal() {
  const { t } = useTranslation();
  const overlay = useRouteOverlay('import');
  const client = useQueryClient();
  const [file, setFile] = useState<File | null>(null);
  const [report, setReport] = useState<SalesImportReport | null>(null);
  const tooLarge = Boolean(file && file.size > MAX_IMPORT_BYTES);

  const mutation = useMutation({
    mutationFn: ({ dryRun }: { dryRun: boolean }) => importProducts(file as File, dryRun),
    onSuccess: (res) => {
      setReport(res);
      if (!res.dry_run) {
        void client.invalidateQueries({ queryKey: salesKeys.all });
        toast.success(t('sales.import.imported'));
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
      title={t('sales.import.title')}
      size="lg"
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
            {t('sales.import.validate')}
          </Button>
          {canImport && (
            <Button
              size="md"
              isLoading={mutation.isPending && !mutation.variables?.dryRun}
              onPress={() => mutation.mutate({ dryRun: false })}
            >
              {t('sales.import.run', { count: report.valid })}
            </Button>
          )}
        </>
      )}
    >
      <div className="flex flex-col gap-4">
        <InfoBubble label={t('sales.import.formatLabel')}>
          <p>{t('sales.import.formatIntro')}</p>
          <p>
            {t('sales.import.columnsLabel')}{' '}
            {IMPORT_COLUMNS.map((c, i) => (
              <span key={c}>
                {i > 0 && ', '}
                <code>{c}</code>
              </span>
            ))}
          </p>
          <p>{t('sales.import.formatNotes')}</p>
        </InfoBubble>
        <FileUpload
          label={t('sales.import.file')}
          accept={['.csv', 'text/csv']}
          value={file}
          hint={t('sales.import.fileHint')}
          onChange={(next) => {
            setFile(next);
            setReport(null);
          }}
        />
        {tooLarge && (
          <p role="alert" className="text-error-primary text-sm">
            {t('sales.import.tooLarge')}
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
  report: SalesImportReport;
  errors: NonNullable<SalesImportReport['errors']>;
}) {
  const { t } = useTranslation();
  if (errors.length > 0) {
    return (
      <div role="alert" className="flex flex-col gap-3">
        <p className="font-semibold text-error-primary text-sm">
          {t('sales.import.invalid', { count: errors.length })}
        </p>
        <DataTable
          label={t('sales.import.errorsTable')}
          rows={errors}
          getRowId={(e) => `${e.line}-${e.column ?? ''}-${e.message}`}
          columns={[
            { id: 'line', header: t('sales.import.line'), cell: (e) => e.line },
            { id: 'column', header: t('sales.import.column'), cell: (e) => e.column || '—' },
            {
              id: 'message',
              header: t('sales.import.message'),
              isRowHeader: true,
              cell: (e) =>
                t(`validation.${e.message}` as 'validation.invalid', { defaultValue: e.message }),
            },
          ]}
        />
      </div>
    );
  }
  if (report.dry_run) {
    return (
      <Notice tone="success" role="status">
        {t('sales.import.dryRunOk', { count: report.valid })}
      </Notice>
    );
  }
  const lines = report.lines ?? [];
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
