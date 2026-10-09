import { useMutation } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { exportFec } from '../../api/financeOps';
import { FormModal } from '../../components/form/FormModal';
import { TextInput } from '../../components/form/fields';
import { toast } from '../../components/toast';
import { saveDownload } from '../../lib/download';
import { Callout, SensitiveNotice, SiteField } from './ui';

/** FEC export of a site and fiscal year: sensitive, audited download. */
export function FecExportModal({
  initialSite,
  initialYear,
  onClose,
}: {
  initialSite: string;
  initialYear: number;
  onClose: () => void;
}) {
  const { t } = useTranslation();
  const [site, setSite] = useState(initialSite);
  const [year, setYear] = useState(String(initialYear));
  const [errors, setErrors] = useState<Record<string, string>>({});
  const run = useMutation({
    mutationFn: () => exportFec(site, Number(year)),
    onSuccess: (file) => {
      saveDownload(file);
      toast.success(t('finance.accounting.fecDone'));
      onClose();
    },
  });

  function submit() {
    const found: Record<string, string> = {};
    if (!site) found.site = 'required';
    if (!/^\d{4}$/.test(year)) found.year = 'invalid';
    setErrors(found);
    if (Object.keys(found).length === 0) run.mutate();
  }

  return (
    <FormModal
      isOpen
      onOpenChange={(o) => !o && onClose()}
      title={t('finance.accounting.fec')}
      onSubmit={submit}
      isSubmitting={run.isPending}
      error={run.error}
      submitLabel={t('finance.accounting.fecDownload', { year })}
    >
      <Callout>{t('finance.accounting.fecNotice')}</Callout>
      <SensitiveNotice />
      <div className="grid gap-4 sm:grid-cols-2">
        <SiteField value={site} onChange={setSite} isRequired error={errors.site} />
        <TextInput
          label={t('finance.accounting.fiscalYear')}
          inputMode="numeric"
          maxLength={4}
          isRequired
          value={year}
          onChange={setYear}
          error={errors.year}
        />
      </div>
    </FormModal>
  );
}
