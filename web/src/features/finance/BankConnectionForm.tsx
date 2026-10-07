import { useMutation, useQueryClient } from '@tanstack/react-query';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import {
  BANK_PROVIDERS,
  type BankProvider,
  type ConnectionInput,
  createConnection,
} from '../../api/bank';
import { ProblemAlert } from '../../app/ProblemAlert';
import { Field } from '../../components/Field';
import { serverFieldErrors } from '../../lib/forms';
import { SensitiveHint, SiteSelect } from './common';
import { bankKeys } from './queries';

export interface ConnectionValues {
  site_id: string;
  provider: BankProvider;
  name: string;
  token: string;
  institution: string;
  country: string;
}

/** Validates a new connection; redirect providers need an institution. */
export function connectionInput(v: ConnectionValues): {
  input?: ConnectionInput;
  errors: Record<string, string>;
} {
  const errors: Record<string, string> = {};
  if (!v.site_id) errors.site_id = 'required';
  if (!v.name.trim()) errors.name = 'required';
  else if (v.name.trim().length > 100) errors.name = 'max';
  if (v.provider === 'wise' && !v.token.trim()) errors.token = 'required';
  const needsBank = v.provider === 'enablebanking';
  if (needsBank && !v.institution.trim()) errors.institution = 'required';
  if ((needsBank || v.institution.trim()) && !/^[A-Za-z]{2}$/.test(v.country.trim())) {
    errors.country = 'country';
  }
  if (Object.keys(errors).length > 0) return { errors };
  return {
    errors,
    input: {
      site_id: v.site_id,
      provider: v.provider,
      name: v.name.trim(),
      token: v.provider === 'wise' ? v.token.trim() : undefined,
      institution:
        v.provider !== 'wise' && v.institution.trim()
          ? { name: v.institution.trim(), country: v.country.trim().toUpperCase() }
          : undefined,
    },
  };
}

/** Leaves the app for the bank consent page (separate for tests). */
export const consentRedirect = {
  go: (url: string) => window.location.assign(url),
};

/** New bank connection: token providers are active at once, redirect providers open the bank. */
export function BankConnectionForm({ onDone }: { onDone: () => void }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const [v, setV] = useState<ConnectionValues>({
    site_id: '',
    provider: 'mock',
    name: '',
    token: '',
    institution: '',
    country: 'FR',
  });
  const [errors, setErrors] = useState<Record<string, string>>({});
  const set = (patch: Partial<ConnectionValues>) => setV((cur) => ({ ...cur, ...patch }));
  const create = useMutation({
    mutationFn: createConnection,
    onSuccess: (c) => {
      void client.invalidateQueries({ queryKey: bankKeys.all });
      if (c.status === 'pending' && c.auth_url) consentRedirect.go(c.auth_url);
      else onDone();
    },
    onError: (err) => setErrors(serverFieldErrors(err)),
  });

  function submit(e: FormEvent) {
    e.preventDefault();
    const { input, errors: found } = connectionInput(v);
    setErrors(found);
    if (input) create.mutate(input);
  }

  const text = (key: 'name' | 'institution' | 'country', extra: object = {}) => (
    <Field name={key} label={t(`finance.bank.fields.${key}`)} error={errors[key]}>
      {(a11y) => (
        <input
          {...a11y}
          {...extra}
          className="input"
          value={v[key]}
          onChange={(e) => set({ [key]: e.target.value })}
        />
      )}
    </Field>
  );

  return (
    <form noValidate onSubmit={submit} className="section" aria-labelledby="bank-new-title">
      <h3 id="bank-new-title">{t('finance.bank.newConnection')}</h3>
      <SensitiveHint />
      <div className="form-grid">
        <SiteSelect
          value={v.site_id}
          onChange={(s) => set({ site_id: s })}
          required
          error={errors.site_id}
        />
        <Field name="provider" label={t('finance.bank.fields.provider')}>
          {(a11y) => (
            <select
              {...a11y}
              className="input"
              value={v.provider}
              onChange={(e) => set({ provider: e.target.value as BankProvider, token: '' })}
            >
              {BANK_PROVIDERS.map((p) => (
                <option key={p} value={p}>
                  {t(`finance.bank.providers.${p}`)}
                </option>
              ))}
            </select>
          )}
        </Field>
        {text('name', { maxLength: 100 })}
        {v.provider === 'wise' && (
          <Field
            name="token"
            label={t('finance.bank.fields.token')}
            hint={t('finance.bank.tokenHint')}
            error={errors.token}
            required
          >
            {(a11y) => (
              <input
                {...a11y}
                type="password"
                className="input"
                autoComplete="off"
                spellCheck={false}
                value={v.token}
                onChange={(e) => set({ token: e.target.value })}
              />
            )}
          </Field>
        )}
        {v.provider !== 'wise' && text('institution', { placeholder: 'LCL' })}
        {v.provider !== 'wise' && text('country', { maxLength: 2 })}
      </div>
      {v.provider !== 'wise' && (
        <p className="muted hint">{t(`finance.bank.providerHelp.${v.provider}`)}</p>
      )}
      {create.isError && <ProblemAlert error={create.error} />}
      <div className="actions">
        <button type="submit" className="button button-primary" disabled={create.isPending}>
          {t('finance.bank.connect')}
        </button>
        <button type="button" className="button" onClick={onDone}>
          {t('confirm.cancel')}
        </button>
      </div>
    </form>
  );
}
