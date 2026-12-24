import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { putFinanceSettings } from '../../api/finance';
import { ACCOUNT_KEYS, type FinanceSettings, JOURNAL_KEYS } from '../../api/financeOpsTypes';
import { FormModal } from '../../components/form/FormModal';
import { CheckboxField, TextAreaField, TextInput } from '../../components/form/fields';
import { useFormValues } from '../../components/form/formValues';
import { useFormSave } from '../../components/form/useFormSave';
import { SensitiveNotice } from '../../components/SensitiveNotice';
import { ELECTRONIC_ADDRESS } from './partyForm';
import { financeKeys } from './queries';

/** Upper case without spaces, undefined when blank. */
const compactUpper = (v = '') => v.replace(/\s/g, '').toUpperCase() || undefined;

/** Validates the settings (IBAN checksum, account numbers, ranges). */
export function settingsErrors(s: FinanceSettings): Record<string, string> {
  const errors: Record<string, string> = {};
  const iban = compactUpper(s.iban);
  if (iban && !validIban(iban)) errors.iban = 'iban';
  if (s.electronic_address && !ELECTRONIC_ADDRESS.test(s.electronic_address)) {
    errors.electronic_address = 'electronic_address';
  }
  const terms = s.payment_terms_days;
  if (terms !== undefined && (!Number.isInteger(terms) || terms < 0 || terms > 60)) {
    errors.payment_terms_days = 'terms';
  }
  const month = s.fiscal_year_start_month;
  if (month !== undefined && (!Number.isInteger(month) || month < 1 || month > 12)) {
    errors.fiscal_year_start_month = 'invalid';
  }
  for (const k of ACCOUNT_KEYS) {
    const v = s.accounts?.[k];
    if (v && !/^\d{3,8}$/.test(v)) errors[`accounts.${k}`] = 'account';
  }
  return errors;
}

/** ISO 13616 checksum (mod 97). */
export function validIban(iban: string): boolean {
  if (!/^[A-Z]{2}\d{2}[A-Z0-9]{10,30}$/.test(iban)) return false;
  const moved = iban.slice(4) + iban.slice(0, 4);
  const digits = moved.replace(/[A-Z]/g, (c) => String(c.charCodeAt(0) - 55));
  let rest = 0;
  for (const ch of digits) rest = (rest * 10 + Number(ch)) % 97;
  return rest === 1;
}

const toNumber = (v: string) => (v.trim() === '' ? undefined : Number(v));

/** Finance settings form: VAT number, bank details, invoicing defaults, accounting mapping. */
export function SettingsFormModal({
  initial,
  onClose,
}: {
  initial: FinanceSettings;
  onClose: () => void;
}) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const [s, set] = useFormValues(initial);
  const { errors, modal } = useFormSave({
    validate: () => {
      const input: FinanceSettings = {
        ...s,
        iban: compactUpper(s.iban),
        vat_number: compactUpper(s.vat_number),
        electronic_address: s.electronic_address?.trim() || undefined,
      };
      return { input, errors: settingsErrors(input) };
    },
    save: putFinanceSettings,
    onSaved: (saved) => {
      client.setQueryData(financeKeys.settings(), saved);
      onClose();
    },
  });

  const grid = 'grid gap-4 @md:grid-cols-2 @2xl:grid-cols-3';
  const legend = 'mb-3 font-semibold text-md text-primary';
  return (
    <FormModal {...modal} onClose={onClose} title={t('finance.sections.settings')} size="xl">
      <SensitiveNotice />
      <div className={grid}>
        {(['vat_number', 'electronic_address', 'iban', 'bic'] as const).map((k) => (
          <TextInput
            key={k}
            label={t(`finance.settings.${k}`)}
            autoComplete="off"
            value={s[k] ?? ''}
            onChange={(v) => set({ [k]: v })}
            error={errors[k]}
          />
        ))}
        <TextInput
          label={t('finance.settings.payment_terms_days')}
          inputMode="numeric"
          value={s.payment_terms_days === undefined ? '' : String(s.payment_terms_days)}
          onChange={(v) => set({ payment_terms_days: toNumber(v) })}
          error={errors.payment_terms_days}
        />
        <TextInput
          label={t('finance.settings.fiscal_year_start_month')}
          inputMode="numeric"
          value={s.fiscal_year_start_month === undefined ? '' : String(s.fiscal_year_start_month)}
          onChange={(v) => set({ fiscal_year_start_month: toNumber(v) })}
          error={errors.fiscal_year_start_month}
        />
      </div>
      <CheckboxField
        label={t('finance.settings.vat_on_debits')}
        checked={s.vat_on_debits ?? false}
        onChange={(on) => set({ vat_on_debits: on })}
      />
      <TextAreaField
        label={t('finance.settings.late_penalty')}
        rows={3}
        value={s.late_penalty ?? ''}
        onChange={(v) => set({ late_penalty: v })}
      />
      <fieldset className={`m-0 min-w-0 border-0 p-0 ${grid}`}>
        <legend className={legend}>{t('finance.settings.accounts')}</legend>
        {ACCOUNT_KEYS.map((k) => (
          <TextInput
            key={k}
            label={t(`finance.settings.accountKeys.${k}`)}
            inputMode="numeric"
            maxLength={8}
            value={s.accounts?.[k] ?? ''}
            onChange={(v) => set({ accounts: { ...s.accounts, [k]: v } })}
            error={errors[`accounts.${k}`]}
          />
        ))}
      </fieldset>
      <fieldset className={`m-0 min-w-0 border-0 p-0 ${grid}`}>
        <legend className={legend}>{t('finance.settings.journals')}</legend>
        {JOURNAL_KEYS.map((k) => (
          <TextInput
            key={k}
            label={t(`finance.settings.journalKeys.${k}`)}
            maxLength={4}
            value={s.journals?.[k] ?? ''}
            onChange={(v) => set({ journals: { ...s.journals, [k]: v } })}
          />
        ))}
      </fieldset>
    </FormModal>
  );
}
