import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { putFinanceSettings } from '../../api/finance';
import { ACCOUNT_KEYS, type FinanceSettings, JOURNAL_KEYS } from '../../api/financeOpsTypes';
import { mergeFieldErrors } from '../../components/form/errors';
import { FormModal } from '../../components/form/FormModal';
import { CheckboxField, TextAreaField, TextInput } from '../../components/form/fields';
import { toast } from '../../components/toast';
import { financeKeys } from './queries';
import { SensitiveNotice } from './ui';

/** Validates the settings (IBAN checksum, account numbers, ranges). */
export function settingsErrors(s: FinanceSettings): Record<string, string> {
  const errors: Record<string, string> = {};
  const iban = (s.iban ?? '').replace(/\s/g, '').toUpperCase();
  if (iban && !validIban(iban)) errors.iban = 'iban';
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
  const [s, setS] = useState<FinanceSettings>(initial);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const set = (patch: Partial<FinanceSettings>) => setS((cur) => ({ ...cur, ...patch }));
  const save = useMutation({
    mutationFn: putFinanceSettings,
    onSuccess: (saved) => {
      client.setQueryData(financeKeys.settings(), saved);
      toast.success(t('common.saved'));
      onClose();
    },
  });
  const all = mergeFieldErrors(errors, save.error);

  function submit() {
    const clean: FinanceSettings = {
      ...s,
      iban: s.iban?.replace(/\s/g, '').toUpperCase() || undefined,
      vat_number: s.vat_number?.replace(/\s/g, '').toUpperCase() || undefined,
    };
    const found = settingsErrors(clean);
    setErrors(found);
    if (Object.keys(found).length === 0) save.mutate(clean);
  }

  const grid = 'grid gap-4 sm:grid-cols-2 lg:grid-cols-3';
  const legend = 'mb-3 font-semibold text-md text-primary';
  return (
    <FormModal
      isOpen
      onOpenChange={(o) => !o && onClose()}
      title={t('finance.sections.settings')}
      size="xl"
      onSubmit={submit}
      isSubmitting={save.isPending}
      error={save.error}
    >
      <SensitiveNotice />
      <div className={grid}>
        {(['vat_number', 'iban', 'bic'] as const).map((k) => (
          <TextInput
            key={k}
            label={t(`finance.settings.${k}`)}
            autoComplete="off"
            value={s[k] ?? ''}
            onChange={(v) => set({ [k]: v })}
            error={all[k]}
          />
        ))}
        <TextInput
          label={t('finance.settings.payment_terms_days')}
          inputMode="numeric"
          value={s.payment_terms_days === undefined ? '' : String(s.payment_terms_days)}
          onChange={(v) => set({ payment_terms_days: toNumber(v) })}
          error={all.payment_terms_days}
        />
        <TextInput
          label={t('finance.settings.fiscal_year_start_month')}
          inputMode="numeric"
          value={s.fiscal_year_start_month === undefined ? '' : String(s.fiscal_year_start_month)}
          onChange={(v) => set({ fiscal_year_start_month: toNumber(v) })}
          error={all.fiscal_year_start_month}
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
            error={all[`accounts.${k}`]}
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
