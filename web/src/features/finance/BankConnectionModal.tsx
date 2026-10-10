import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import {
  BANK_PROVIDERS,
  type BankProvider,
  type ConnectionInput,
  createConnection,
} from '../../api/bank';
import { mergeFieldErrors } from '../../components/form/errors';
import { FormModal } from '../../components/form/FormModal';
import { SelectField, TextInput } from '../../components/form/fields';
import { toast } from '../../components/toast';
import { consentRedirect } from './BankConnections';
import { bankKeys } from './queries';
import { SensitiveNotice, SiteField } from './ui';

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

/** New bank connection: token providers are active at once, redirect providers open the bank. */
export function BankConnectionModal({ onClose }: { onClose: () => void }) {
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
      if (c.status === 'pending' && c.auth_url) {
        consentRedirect.go(c.auth_url);
        return;
      }
      toast.success(t('finance.bank.consentOk'));
      onClose();
    },
  });
  const all = mergeFieldErrors(errors, create.error);

  return (
    <FormModal
      isOpen
      onOpenChange={(o) => !o && onClose()}
      title={t('finance.bank.newConnection')}
      onSubmit={() => {
        const { input, errors: found } = connectionInput(v);
        setErrors(found);
        if (input) create.mutate(input);
      }}
      isSubmitting={create.isPending}
      error={create.error}
      submitLabel={t('finance.bank.connect')}
    >
      <SensitiveNotice />
      <div className="grid gap-4 sm:grid-cols-2">
        <SiteField
          defaultToMember
          value={v.site_id}
          onChange={(s) => set({ site_id: s })}
          isRequired
          error={all.site_id}
        />
        <SelectField
          label={t('finance.bank.fields.provider')}
          value={v.provider}
          onChange={(p) => set({ provider: p as BankProvider, token: '' })}
          options={BANK_PROVIDERS.map((p) => ({ id: p, label: t(`finance.bank.providers.${p}`) }))}
        />
        <TextInput
          label={t('finance.bank.fields.name')}
          isRequired
          maxLength={100}
          value={v.name}
          onChange={(name) => set({ name })}
          error={all.name}
        />
        {v.provider === 'wise' ? (
          <TextInput
            label={t('finance.bank.fields.token')}
            hint={t('finance.bank.tokenHint')}
            type="password"
            autoComplete="off"
            isRequired
            value={v.token}
            onChange={(token) => set({ token })}
            error={all.token}
          />
        ) : (
          <>
            <TextInput
              label={t('finance.bank.fields.institution')}
              placeholder="LCL"
              value={v.institution}
              onChange={(institution) => set({ institution })}
              error={all.institution}
            />
            <TextInput
              label={t('finance.bank.fields.country')}
              maxLength={2}
              value={v.country}
              onChange={(country) => set({ country })}
              error={all.country}
            />
          </>
        )}
      </div>
      {v.provider !== 'wise' && (
        <p className="text-sm text-tertiary">{t(`finance.bank.providerHelp.${v.provider}`)}</p>
      )}
    </FormModal>
  );
}
