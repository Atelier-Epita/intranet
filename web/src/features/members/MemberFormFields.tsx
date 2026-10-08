import { useTranslation } from 'react-i18next';
import { POLES } from '../../api/memberTypes';
import { CheckboxGroup } from '../../components/form/CheckboxGroup';
import { DateField } from '../../components/form/DateField';
import { SelectField, TextInput } from '../../components/form/fields';
import type { MemberFormMode, MemberValues } from './memberForm';
import { statusLabel, useSites, useStatuses } from './queries';

export interface MemberFormFieldsProps {
  mode: MemberFormMode;
  values: MemberValues;
  onChange: (values: MemberValues) => void;
  errors: Record<string, string>;
  /** Whether the private fields (e-mail, phone, birth date) are editable. */
  showPrivate: boolean;
}

const DEFAULT = '__default';

/** Inputs of the member forms (creation, administration, own profile). */
export function MemberFormFields({
  mode,
  values,
  onChange,
  errors,
  showPrivate,
}: MemberFormFieldsProps) {
  const { t, i18n } = useTranslation();
  const statuses = useStatuses();
  const sites = useSites();
  const set = <K extends keyof MemberValues>(key: K, value: MemberValues[K]) =>
    onChange({ ...values, [key]: value });
  const names = mode !== 'self';
  const text = (key: 'first_name' | 'last_name' | 'display_name' | 'pronouns', max: number) => (
    <TextInput
      label={t(`members.fields.${key}`)}
      value={values[key]}
      onChange={(v) => set(key, v)}
      maxLength={max}
      autoComplete="off"
      error={errors[key]}
      isRequired={key === 'first_name' || key === 'last_name'}
    />
  );

  return (
    <>
      <div className="grid gap-4 sm:grid-cols-2">
        {names && text('first_name', 64)}
        {names && text('last_name', 64)}
        {text('display_name', 64)}
        {text('pronouns', 32)}
        {showPrivate && (
          <>
            <TextInput
              label={t('members.fields.personal_email')}
              type="email"
              autoComplete="off"
              value={values.personal_email}
              onChange={(v) => set('personal_email', v)}
              error={errors.personal_email}
            />
            <TextInput
              label={t('members.fields.phone')}
              type="tel"
              autoComplete="off"
              maxLength={24}
              value={values.phone}
              onChange={(v) => set('phone', v)}
              error={errors.phone}
            />
            <DateField
              label={t('members.fields.birth_date')}
              value={values.birth_date}
              onChange={(v) => set('birth_date', v)}
              error={errors.birth_date}
            />
          </>
        )}
        <SelectField
          label={t('members.fields.locale')}
          value={values.locale || DEFAULT}
          onChange={(v) => set('locale', v === DEFAULT ? '' : (v as MemberValues['locale']))}
          options={[
            { id: DEFAULT, label: t('members.filters.default') },
            { id: 'fr', label: t('prefs.fr') },
            { id: 'en', label: t('prefs.en') },
          ]}
          error={errors.locale}
        />
        {mode === 'create' && (
          <SelectField
            label={t('members.fields.status')}
            value={values.status || DEFAULT}
            onChange={(v) => set('status', v === DEFAULT ? '' : v)}
            options={[
              { id: DEFAULT, label: t('members.filters.default') },
              ...(statuses.data ?? []).map((s) => ({
                id: s.key,
                label: statusLabel(statuses.data, s.key, i18n.language),
              })),
            ]}
            error={errors.status}
          />
        )}
      </div>
      {names && (
        <>
          <CheckboxGroup
            legend={t('members.fields.poles')}
            options={POLES.map((p) => ({ id: p, label: t(`members.poles.${p}`) }))}
            value={values.poles}
            onChange={(poles) => set('poles', poles as MemberValues['poles'])}
          />
          <CheckboxGroup
            legend={t('members.fields.sites')}
            options={(sites.data ?? []).map((s) => ({ id: s.id, label: s.name }))}
            value={values.site_ids}
            onChange={(ids) => set('site_ids', ids)}
            error={errors.site_ids ? 'site' : undefined}
          />
        </>
      )}
    </>
  );
}
