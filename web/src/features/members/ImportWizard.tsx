import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { importMembersCsv } from '../../api/members';
import type { ImportReport } from '../../api/memberTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { FileUpload } from '../../components/form/FileUpload';
import { InfoBubble } from '../../components/InfoBubble';
import { AppModal } from '../../components/overlay/AppModal';
import { toast } from '../../components/toast';
import { ImportResult } from './ImportResult';
import { memberKeys } from './queries';

const MAX_BYTES = 1024 * 1024;
const COLUMNS = ['first_name', 'last_name', 'personal_email', 'phone', 'poles', 'site', 'status'];

/**
 * CSV import wizard: choose a file, run a dry run validating the whole file, then import the
 * valid file and show the per-line report.
 */
export function ImportWizard({ onClose }: { onClose: () => void }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const [file, setFile] = useState<File | null>(null);
  const [report, setReport] = useState<ImportReport | null>(null);
  const tooLarge = file !== null && file.size > MAX_BYTES;
  const mutation = useMutation({
    mutationFn: ({ f, dryRun }: { f: File; dryRun: boolean }) => importMembersCsv(f, dryRun),
    onSuccess: (res) => {
      setReport(res);
      if (!res.dry_run) {
        void client.invalidateQueries({ queryKey: memberKeys.lists() });
        toast.success(
          t('members.import.done', { count: res.lines?.filter((l) => !l.error).length ?? 0 }),
        );
      }
    },
  });
  const done = report !== null && !report.dry_run;
  const canImport =
    report?.dry_run === true && (report.errors ?? []).length === 0 && report.valid > 0;

  function choose(f: File | null) {
    setReport(null);
    mutation.reset();
    setFile(f);
  }

  const footer = done ? (
    <Button onPress={onClose}>{t('common.close')}</Button>
  ) : (
    <>
      <Button color="secondary" onPress={onClose} isDisabled={mutation.isPending}>
        {t('ui.modal.cancel')}
      </Button>
      {canImport && file ? (
        <Button
          isLoading={mutation.isPending}
          showTextWhileLoading
          onPress={() => mutation.mutate({ f: file, dryRun: false })}
        >
          {t('members.import.run', { count: report.valid })}
        </Button>
      ) : (
        <Button
          isDisabled={!file || tooLarge}
          isLoading={mutation.isPending}
          showTextWhileLoading
          onPress={() => file && mutation.mutate({ f: file, dryRun: true })}
        >
          {t('members.import.validate')}
        </Button>
      )}
    </>
  );

  return (
    <AppModal
      isOpen
      onOpenChange={(open) => !open && onClose()}
      title={t('members.import.title')}
      description={t('members.import.lead')}
      size="lg"
      isDismissable={false}
      footer={footer}
    >
      <ol aria-label={t('members.import.steps')} className="mb-5 flex flex-wrap gap-2 text-sm">
        {(['file', 'check', 'import'] as const).map((step, i) => {
          const current = done ? 2 : report?.dry_run ? 1 : 0;
          return (
            <li
              key={step}
              aria-current={i === current ? 'step' : undefined}
              className="flex items-center gap-2 rounded-full px-3 py-1 ring-1 ring-secondary aria-[current=step]:bg-brand-solid aria-[current=step]:font-semibold aria-[current=step]:text-black aria-[current=step]:ring-0"
            >
              <span aria-hidden="true">{i + 1}</span>
              {t(`members.import.stepNames.${step}`)}
            </li>
          );
        })}
      </ol>
      {!done && (
        <div className="flex flex-col gap-4">
          <InfoBubble label={t('members.import.formatLabel')}>
            <FormatHelp />
          </InfoBubble>
          <FileUpload
            label={t('members.import.file')}
            value={file}
            onChange={choose}
            accept={['.csv', 'text/csv']}
            hint={t('members.import.fileHint')}
          />
          {tooLarge && (
            <p role="alert" className="text-error-primary text-sm">
              {t('members.import.tooLarge')}
            </p>
          )}
        </div>
      )}
      {mutation.isError && (
        <div className="mt-4">
          <ProblemAlert error={mutation.error} />
        </div>
      )}
      {report && (
        <div className="mt-4">
          <ImportResult report={report} />
        </div>
      )}
    </AppModal>
  );
}

function FormatHelp() {
  const { t } = useTranslation();
  return (
    <div className="flex flex-col gap-3" data-ui>
      <p>{t('members.import.formatIntro')}</p>
      <div className="overflow-x-auto">
        <table className="w-full text-left text-sm">
          <thead className="text-secondary">
            <tr>
              <th scope="col" className="py-1 pr-3">
                {t('members.import.column')}
              </th>
              <th scope="col" className="py-1 pr-3">
                {t('members.import.required')}
              </th>
              <th scope="col" className="py-1">
                {t('members.import.format')}
              </th>
            </tr>
          </thead>
          <tbody>
            {COLUMNS.map((c) => (
              <tr key={c} className="border-secondary border-t align-top">
                <td className="py-1 pr-3">
                  <code>{c}</code>
                </td>
                <td className="py-1 pr-3">
                  {c.endsWith('_name') ? t('members.import.yes') : t('members.import.no')}
                </td>
                <td className="py-1">
                  {t(`members.import.columns.${c}` as 'members.import.columns.phone')}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <p>{t('members.import.formatOutro')}</p>
    </div>
  );
}
