import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Download01, RefreshCcw01, UploadCloud02 } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import {
  downloadQuoteTemplate,
  listQuoteTemplates,
  previewQuoteTemplate,
  previewTemplateFile,
  publishQuoteTemplate,
  type QuoteTemplate,
  restoreQuoteTemplate,
} from '../../api/quoteTemplates';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useStepUpRetry } from '../../app/stepUp';
import { Card } from '../../components/Card';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { FileUpload } from '../../components/form/FileUpload';
import { FormModal } from '../../components/form/FormModal';
import { TextAreaField } from '../../components/form/fields';
import { useFormValues } from '../../components/form/formValues';
import { useFormSave } from '../../components/form/useFormSave';
import { useConfirm } from '../../components/overlay/ConfirmDialog';
import { StatusBadge } from '../../components/StatusBadge';
import { toast } from '../../components/toast';
import { formatDateTime } from '../../lib/dates';
import { saveDownload } from '../../lib/download';
import { usePagedList } from '../../lib/usePagedList';
import { PreviewButton } from './PreviewButton';
import { financeKeys } from './queries';

/** Largest archive accepted by the finance service. */
const MAX_BYTES = 5 * 1024 * 1024;

/** Versions of the quote template: see, download, publish, and go back to one. */
export function QuoteTemplates() {
  const { t, i18n } = useTranslation();
  const client = useQueryClient();
  const confirm = useConfirm();
  const retry = useStepUpRetry();
  const [publishing, setPublishing] = useState(false);
  const list = usePagedList(financeKeys.quoteTemplates(), {}, listQuoteTemplates);
  const save = useMutation({
    mutationFn: downloadQuoteTemplate,
    onSuccess: saveDownload,
  });
  const restore = useMutation({
    mutationFn: (id: string) => retry(() => restoreQuoteTemplate(id)),
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: financeKeys.quoteTemplates() });
      toast.success(t('finance.templates.restored'));
    },
  });

  async function askRestore(v: QuoteTemplate) {
    const ok = await confirm({
      title: t('finance.templates.restore'),
      description: t('finance.templates.restoreConfirm', { number: v.number }),
      confirmLabel: t('finance.templates.restore'),
    });
    if (ok) restore.mutate(v.id);
  }

  const columns: Column<QuoteTemplate>[] = [
    {
      id: 'number',
      header: t('finance.templates.version'),
      isRowHeader: true,
      cell: (v) => (
        <span className="flex flex-wrap items-center gap-2">
          {t('documents.publishedOn', {
            number: v.number,
            date: formatDateTime(v.published_at, i18n.language),
          })}
          {v.current && <StatusBadge tone="success">{t('finance.templates.current')}</StatusBadge>}
        </span>
      ),
    },
    {
      id: 'note',
      header: t('finance.templates.note'),
      hideBelow: 'sm',
      cell: (v) => v.change_note || '—',
    },
    {
      id: 'actions',
      header: t('finance.templates.actions'),
      cell: (v) => (
        <div className="flex flex-wrap gap-2">
          <PreviewButton
            size="sm"
            lead={t('finance.templates.sample')}
            prepare={() => v.id}
            fetch={previewQuoteTemplate}
          />
          <Button
            size="sm"
            color="secondary"
            iconLeading={Download01}
            isLoading={save.isPending && save.variables === v.id}
            onPress={() => save.mutate(v.id)}
          >
            {t('finance.templates.download')}
          </Button>
          {!v.current && (
            <Button
              size="sm"
              color="secondary"
              iconLeading={RefreshCcw01}
              isLoading={restore.isPending && restore.variables === v.id}
              onPress={() => void askRestore(v)}
            >
              {t('finance.templates.restore')}
            </Button>
          )}
        </div>
      ),
    },
  ];
  const error = save.error ?? restore.error;
  return (
    <Card
      title={t('finance.templates.title')}
      description={t('finance.templates.lead')}
      action={
        <Button size="sm" iconLeading={UploadCloud02} onPress={() => setPublishing(true)}>
          {t('finance.templates.publish')}
        </Button>
      }
    >
      {error && <ProblemAlert error={error} />}
      <DataTable
        {...list}
        label={t('finance.templates.title')}
        columns={columns}
        getRowId={(v) => v.id}
      />
      {publishing && <PublishTemplateModal onClose={() => setPublishing(false)} />}
    </Card>
  );
}

function PublishTemplateModal({ onClose }: { onClose: () => void }) {
  const { t } = useTranslation();
  const retry = useStepUpRetry();
  const [v, set] = useFormValues({ file: null as File | null, note: '' });
  const { check, errors, modal } = useFormSave({
    validate: () => {
      const { file } = v;
      if (!file) return { errors: { file: 'required' } };
      if (file.size > MAX_BYTES) return { errors: { file: 'file_size' } };
      return { input: { file, note: v.note.trim() } };
    },
    save: ({ file, note }) => retry(() => publishQuoteTemplate(file, note)),
    invalidate: [financeKeys.quoteTemplates()],
    success: t('finance.templates.published'),
    onSaved: onClose,
  });
  return (
    <FormModal
      {...modal}
      onClose={onClose}
      title={t('finance.templates.publish')}
      description={t('finance.templates.publishLead')}
      submitLabel={t('finance.templates.submit')}
    >
      <FileUpload
        label={t('finance.templates.file')}
        accept={['.zip']}
        hint={t('finance.templates.fileHint')}
        value={v.file}
        onChange={(file) => set({ file })}
        error={errors.file}
      />
      <TextAreaField
        label={t('finance.templates.note')}
        rows={2}
        maxLength={1000}
        value={v.note}
        onChange={(note) => set({ note })}
        error={errors.change_note}
      />
      <div>
        <PreviewButton
          lead={t('finance.templates.sample')}
          prepare={() => check()?.file}
          fetch={previewTemplateFile}
        />
      </div>
    </FormModal>
  );
}
