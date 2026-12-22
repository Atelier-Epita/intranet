import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { exportFec } from '../../api/financeOps';
import { FormModal } from '../../components/form/FormModal';
import { TextInput } from '../../components/form/fields';
import { useFormSave } from '../../components/form/useFormSave';
import { saveDownload } from '../../lib/download';
import { SiteField } from '../common/SiteField';
import { Callout } from './ui';

/** FEC export of a site and fiscal year: audited download. */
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
  const { errors, modal } = useFormSave({
    validate: () => ({
      input: Number(year),
      errors: {
        site: site ? undefined : 'required',
        year: /^\d{4}$/.test(year) ? undefined : 'invalid',
      },
    }),
    save: (fiscalYear) => exportFec(site, fiscalYear),
    success: t('finance.accounting.fecDone'),
    onSaved: (file) => {
      saveDownload(file);
      onClose();
    },
  });

  return (
    <FormModal
      {...modal}
      onClose={onClose}
      title={t('finance.accounting.fec')}
      submitLabel={t('finance.accounting.fecDownload', { year })}
    >
      <Callout>{t('finance.accounting.fecNotice')}</Callout>
      <div className="grid @md:grid-cols-2 gap-4">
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
