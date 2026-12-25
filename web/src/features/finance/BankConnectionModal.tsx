import { useTranslation } from 'react-i18next';
import {
  BANK_PROVIDERS,
  type BankProvider,
  type ConnectionInput,
  createConnection,
} from '../../api/bank';
import { FormModal } from '../../components/form/FormModal';
import { SelectField, TextInput } from '../../components/form/fields';
import { bindFields, useFormValues } from '../../components/form/formValues';
import { useFormSave } from '../../components/form/useFormSave';
import { SensitiveNotice } from '../../components/SensitiveNotice';
import { toast } from '../../components/toast';
import { SiteField } from '../common/SiteField';
import { consentRedirect } from './BankConnections';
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

/** New bank connection: token providers are active at once, redirect providers open the bank. */
export function BankConnectionModal({ onClose }: { onClose: () => void }) {
  const { t } = useTranslation();
  const [v, set] = useFormValues<ConnectionValues>({
    site_id: '',
    provider: 'mock',
    name: '',
    token: '',
    institution: '',
    country: 'FR',
  });
  const { errors, modal } = useFormSave({
    validate: () => connectionInput(v),
    save: createConnection,
    invalidate: [bankKeys.all],
    success: null,
    onSaved: (created) => {
      if (created.status === 'pending' && created.auth_url) {
        consentRedirect.go(created.auth_url);
        return;
      }
      toast.success(t('finance.bank.consentOk'));
      onClose();
    },
  });
  const field = bindFields(v, set, errors);

  return (
    <FormModal
      {...modal}
      onClose={onClose}
      title={t('finance.bank.newConnection')}
      submitLabel={t('finance.bank.connect')}
    >
      <SensitiveNotice />
      <div className="grid gap-4 @md:grid-cols-2">
        <SiteField defaultToMember {...field('site_id')} isRequired />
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
          {...field('name')}
        />
        {v.provider === 'wise' ? (
          <TextInput
            label={t('finance.bank.fields.token')}
            hint={t('finance.bank.tokenHint')}
            type="password"
            autoComplete="off"
            isRequired
            {...field('token')}
          />
        ) : (
          <>
            <TextInput
              label={t('finance.bank.fields.institution')}
              placeholder="LCL"
              {...field('institution')}
            />
            <TextInput
              label={t('finance.bank.fields.country')}
              maxLength={2}
              {...field('country')}
            />
          </>
        )}
      </div>
      {v.provider !== 'wise' && (
        <p className="text-tertiary text-sm">{t(`finance.bank.providerHelp.${v.provider}`)}</p>
      )}
    </FormModal>
  );
}
