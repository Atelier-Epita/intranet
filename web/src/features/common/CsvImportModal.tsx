import { type QueryKey, useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { type ReactNode, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ProblemAlert } from '../../app/ProblemAlert';
import { DataTable } from '../../components/data-table/DataTable';
import { FileUpload } from '../../components/form/FileUpload';
import { InfoBubble } from '../../components/InfoBubble';
import { Notice } from '../../components/Notice';
import { AppModal } from '../../components/overlay/AppModal';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { toast } from '../../components/toast';

const MAX_BYTES = 5 * 1024 * 1024;

interface CsvReport {
  dry_run: boolean;
  valid: number;
  errors?: { line: number; column?: string; message: string }[] | null;
}

export interface CsvImportModalProps<R extends CsvReport> {
  /** Translation group: the texts come from `<texts>.import`. */
  texts: 'inventory' | 'sales';
  run: (file: File, dryRun: boolean) => Promise<R>;
  /** Queries refreshed after an import. */
  invalidate: QueryKey;
  columns: readonly string[];
  /** Format help around the list of columns. */
  notes: ReactNode;
  /** Choices shown above the form; `clear` drops the last report. */
  before?: (clear: () => void) => ReactNode;
  /** Report of a finished import. */
  done: (report: R) => ReactNode;
}

/** CSV import (`?modal=import`): format, file, dry run with line errors, then import. */
export function CsvImportModal<R extends CsvReport>(props: CsvImportModalProps<R>) {
  const { run, invalidate, columns, notes, before, done } = props;
  const texts = `${props.texts}.import` as const;
  const { t } = useTranslation();
  const overlay = useRouteOverlay('import');
  const client = useQueryClient();
  const [file, setFile] = useState<File | null>(null);
  const [report, setReport] = useState<R | null>(null);
  const tooLarge = Boolean(file && file.size > MAX_BYTES);
  const mutation = useMutation({
    mutationFn: ({ dryRun }: { dryRun: boolean }) => run(file as File, dryRun),
    onSuccess: (res) => {
      setReport(res);
      if (!res.dry_run) {
        void client.invalidateQueries({ queryKey: invalidate });
        toast.success(t(`${texts}.imported`));
      }
    },
  });

  function close() {
    setFile(null);
    setReport(null);
    mutation.reset();
    overlay.close();
  }

  const errors = [...(report?.errors ?? [])].sort((a, b) => a.line - b.line);
  const canImport = report?.dry_run && errors.length === 0 && report.valid > 0;
  return (
    <AppModal
      isOpen={overlay.isOpen}
      onClose={close}
      title={t(`${texts}.title`)}
      size="lg"
      footer={
        <>
          <Button color="secondary" size="md" onPress={close}>
            {t('common.close')}
          </Button>
          <Button
            color={canImport ? 'secondary' : 'primary'}
            size="md"
            isDisabled={!file || tooLarge}
            isLoading={mutation.isPending && mutation.variables.dryRun}
            onPress={() => mutation.mutate({ dryRun: true })}
          >
            {t(`${texts}.validate`)}
          </Button>
          {canImport && (
            <Button
              size="md"
              isLoading={mutation.isPending && !mutation.variables.dryRun}
              onPress={() => mutation.mutate({ dryRun: false })}
            >
              {t(`${texts}.run`, { count: report.valid })}
            </Button>
          )}
        </>
      }
    >
      <div className="flex flex-col gap-4">
        {before?.(() => setReport(null))}
        <InfoBubble label={t(`${texts}.formatLabel`)}>
          <p>{t(`${texts}.formatIntro`)}</p>
          <p>
            {t(`${texts}.columnsLabel`)}{' '}
            {columns.map((c, i) => (
              <span key={c}>
                {i > 0 && ', '}
                <code>{c}</code>
              </span>
            ))}
          </p>
          {notes}
        </InfoBubble>
        <FileUpload
          label={t(`${texts}.file`)}
          accept={['.csv', 'text/csv']}
          value={file}
          hint={t(`${texts}.fileHint`)}
          onChange={(next) => {
            setFile(next);
            setReport(null);
          }}
        />
        {tooLarge && (
          <p role="alert" className="text-error-primary text-sm">
            {t(`${texts}.tooLarge`)}
          </p>
        )}
        {mutation.isError && <ProblemAlert error={mutation.error} />}
        {errors.length > 0 && (
          <div role="alert" className="flex flex-col gap-3">
            <p className="font-semibold text-error-primary text-sm">
              {t(`${texts}.invalid`, { count: errors.length })}
            </p>
            <DataTable
              label={t(`${texts}.errorsTable`)}
              rows={errors}
              getRowId={(e) => `${e.line}-${e.column ?? ''}-${e.message}`}
              columns={[
                { id: 'line', header: t(`${texts}.line`), cell: (e) => e.line },
                { id: 'column', header: t(`${texts}.column`), cell: (e) => e.column || '—' },
                {
                  id: 'message',
                  header: t(`${texts}.message`),
                  isRowHeader: true,
                  cell: (e) =>
                    t(`validation.${e.message}` as 'validation.invalid', {
                      defaultValue: e.message,
                    }),
                },
              ]}
            />
          </div>
        )}
        {report?.dry_run && errors.length === 0 && (
          <Notice tone="success" role="status">
            {t(`${texts}.dryRunOk`, { count: report.valid })}
          </Notice>
        )}
        {report && !report.dry_run && errors.length === 0 && done(report)}
      </div>
    </AppModal>
  );
}
