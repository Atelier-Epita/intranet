import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { getFinanceSettings, putFinanceSettings } from '../../api/finance';
import { ACCOUNT_KEYS, type FinanceSettings, JOURNAL_KEYS } from '../../api/financeOpsTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { Field } from '../../components/Field';
import { serverFieldErrors } from '../../lib/forms';
import { SensitiveHint } from './common';
import { financeKeys } from './queries';

/** Validates the settings (IBAN checksum, account numbers, ranges). */
export function settingsErrors(s: FinanceSettings): Record<string, string> {
  const errors: Record<string, string> = {};
  const iban = (s.iban ?? '').replace(/\s/g, '').toUpperCase();
  if (iban && !validIban(iban)) errors.iban = 'iban';
  const terms = s.payment_terms_days;
  if (terms !== undefined && (!Number.isInteger(terms) || terms < 0 || terms > 60)) {
    errors.payment_terms_days = 'terms';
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

/** Finance settings: VAT number, bank details, invoicing defaults, accounting mapping. */
export function SettingsPage() {
  const { t } = useTranslation();
  const query = useQuery({
    queryKey: financeKeys.settings(),
    queryFn: ({ signal }) => getFinanceSettings(signal),
  });
  return (
    <section aria-labelledby="fin-settings-title">
      <h2 id="fin-settings-title">{t('finance.sections.settings')}</h2>
      <SensitiveHint />
      <QueryState query={query} lines={8}>
        {(s) => <SettingsForm key={s.updated_at ?? ''} initial={s} />}
      </QueryState>
    </section>
  );
}

function SettingsForm({ initial }: { initial: FinanceSettings }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const [s, setS] = useState<FinanceSettings>(initial);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const save = useMutation({
    mutationFn: putFinanceSettings,
    onSuccess: (saved) => client.setQueryData(financeKeys.settings(), saved),
    onError: (err) => setErrors(serverFieldErrors(err)),
  });
  const set = (patch: Partial<FinanceSettings>) => setS((cur) => ({ ...cur, ...patch }));

  function submit(e: FormEvent) {
    e.preventDefault();
    const clean: FinanceSettings = {
      ...s,
      iban: s.iban?.replace(/\s/g, '').toUpperCase() || undefined,
      vat_number: s.vat_number?.replace(/\s/g, '').toUpperCase() || undefined,
    };
    const found = settingsErrors(clean);
    setErrors(found);
    if (Object.keys(found).length === 0) save.mutate(clean);
  }

  const str = (key: 'vat_number' | 'iban' | 'bic', extra: object = {}) => (
    <Field name={key} label={t(`finance.settings.${key}`)} error={errors[key]}>
      {(a11y) => (
        <input
          {...a11y}
          {...extra}
          className="input"
          autoComplete="off"
          value={s[key] ?? ''}
          onChange={(e) => set({ [key]: e.target.value })}
        />
      )}
    </Field>
  );
  const num = (key: 'payment_terms_days' | 'fiscal_year_start_month', max: number) => (
    <Field name={key} label={t(`finance.settings.${key}`)} error={errors[key]}>
      {(a11y) => (
        <input
          {...a11y}
          type="number"
          min={key === 'fiscal_year_start_month' ? 1 : 0}
          max={max}
          className="input"
          value={s[key] ?? ''}
          onChange={(e) =>
            set({ [key]: e.target.value === '' ? undefined : Number(e.target.value) })
          }
        />
      )}
    </Field>
  );

  return (
    <form noValidate onSubmit={submit}>
      <div className="form-grid">
        {str('vat_number')}
        {str('iban', { spellCheck: false })}
        {str('bic', { spellCheck: false })}
        {num('payment_terms_days', 60)}
        {num('fiscal_year_start_month', 12)}
        <label className="choice">
          <input
            type="checkbox"
            checked={s.vat_on_debits ?? false}
            onChange={(e) => set({ vat_on_debits: e.target.checked })}
          />
          {t('finance.settings.vat_on_debits')}
        </label>
      </div>
      <Field name="late_penalty" label={t('finance.settings.late_penalty')}>
        {(a11y) => (
          <textarea
            {...a11y}
            className="input"
            rows={3}
            value={s.late_penalty ?? ''}
            onChange={(e) => set({ late_penalty: e.target.value })}
          />
        )}
      </Field>
      <fieldset className="form-grid">
        <legend>{t('finance.settings.accounts')}</legend>
        {ACCOUNT_KEYS.map((k) => (
          <Field
            key={k}
            name={`accounts.${k}`}
            label={t(`finance.settings.accountKeys.${k}`)}
            error={errors[`accounts.${k}`]}
          >
            {(a11y) => (
              <input
                {...a11y}
                className="input"
                inputMode="numeric"
                maxLength={8}
                value={s.accounts?.[k] ?? ''}
                onChange={(e) => set({ accounts: { ...s.accounts, [k]: e.target.value } })}
              />
            )}
          </Field>
        ))}
      </fieldset>
      <fieldset className="form-grid">
        <legend>{t('finance.settings.journals')}</legend>
        {JOURNAL_KEYS.map((k) => (
          <Field key={k} name={`journals.${k}`} label={t(`finance.settings.journalKeys.${k}`)}>
            {(a11y) => (
              <input
                {...a11y}
                className="input"
                maxLength={4}
                value={s.journals?.[k] ?? ''}
                onChange={(e) => set({ journals: { ...s.journals, [k]: e.target.value } })}
              />
            )}
          </Field>
        ))}
      </fieldset>
      {save.isError && <ProblemAlert error={save.error} />}
      {save.isSuccess && (
        <p role="status" className="success">
          {t('common.saved')}
        </p>
      )}
      <button type="submit" className="button button-primary" disabled={save.isPending}>
        {t('common.save')}
      </button>
    </form>
  );
}
