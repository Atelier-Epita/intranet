import { useMutation } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Download01 } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import type { Download } from '../../api/client';
import { DEFAULT_PRINT, type Line, PRINT_OPTIONS, type PrintOptions } from '../../api/financeTypes';
import { FormModal } from '../../components/form/FormModal';
import { SelectField, ToggleField } from '../../components/form/fields';
import { saveDownload } from '../../lib/download';
import { type DetailItem, DownloadButton } from './ui';

/** Layout of the PDF of a quote or an invoice. */
export function PrintFields({
  value,
  onChange,
}: {
  value: PrintOptions;
  onChange: (value: PrintOptions) => void;
}) {
  const { t } = useTranslation();
  const set = (patch: Partial<PrintOptions>) => onChange({ ...value, ...patch });
  return (
    <div className="flex flex-col gap-4">
      <p className="text-tertiary text-sm">{t('finance.print.hint')}</p>
      <SelectField
        label={t('finance.print.options')}
        value={value.options}
        onChange={(options) => set({ options: options as PrintOptions['options'] })}
        options={PRINT_OPTIONS.map((o) => ({ id: o, label: t(`finance.print.layouts.${o}`) }))}
      />
      <ToggleField
        label={t('finance.print.personalization')}
        hint={t('finance.print.personalizationHint')}
        checked={value.personalization}
        onChange={(personalization) => set({ personalization })}
      />
      <ToggleField
        label={t('finance.print.images')}
        hint={t('finance.print.imagesHint')}
        checked={value.images}
        onChange={(images) => set({ images })}
      />
    </div>
  );
}

/** Whether the layout changes anything to the PDF of these lines. */
export const hasLayout = (lines: readonly Line[] | undefined) =>
  (lines ?? []).some((l) => l.parent_id || l.personalization?.length);

interface PrintedDoc {
  lines?: Line[];
  print?: PrintOptions;
}

/** Download of a draft: asks for the layout when it matters, starting from the saved one. */
export function DraftPdfButton({
  doc,
  label,
  fetch,
}: {
  doc: PrintedDoc;
  label: string;
  fetch: (print?: PrintOptions) => Promise<Download>;
}) {
  const [isOpen, setIsOpen] = useState(false);
  if (!hasLayout(doc.lines)) return <DownloadButton label={label} fetch={() => fetch()} />;
  return (
    <>
      <Button
        color="secondary"
        size="sm"
        iconLeading={Download01}
        aria-haspopup="dialog"
        onPress={() => setIsOpen(true)}
      >
        {label}
      </Button>
      {isOpen && (
        <PrintDialog
          label={label}
          initial={doc.print ?? DEFAULT_PRINT}
          fetch={fetch}
          onClose={() => setIsOpen(false)}
        />
      )}
    </>
  );
}

function PrintDialog({
  label,
  initial,
  fetch,
  onClose,
}: {
  label: string;
  initial: PrintOptions;
  fetch: (print: PrintOptions) => Promise<Download>;
  onClose: () => void;
}) {
  const { t } = useTranslation();
  const [print, setPrint] = useState(initial);
  const run = useMutation({
    mutationFn: () => fetch(print),
    onSuccess: (file) => {
      saveDownload(file);
      onClose();
    },
  });
  return (
    <FormModal
      onClose={onClose}
      title={t('finance.print.title')}
      description={t('finance.print.once')}
      size="sm"
      submitLabel={label}
      onSubmit={() => run.mutate()}
      isSubmitting={run.isPending}
      error={run.error}
    >
      <PrintFields value={print} onChange={setPrint} />
    </FormModal>
  );
}

/** Layout of a sent or issued document, which no longer changes. */
export function useFrozenPrint(doc: PrintedDoc): DetailItem {
  const { t } = useTranslation();
  if (!hasLayout(doc.lines)) return undefined;
  const print = doc.print ?? DEFAULT_PRINT;
  const parts = [
    t(`finance.print.layouts.${print.options}`),
    print.personalization && t('finance.print.personalization'),
    print.images && t('finance.print.images'),
  ];
  return {
    label: t('finance.print.title'),
    value: (
      <>
        {parts.filter(Boolean).join(' · ')}
        <span className="text-tertiary block text-xs">{t('finance.print.frozen')}</span>
      </>
    ),
  };
}
