import { useTranslation } from 'react-i18next';
import { POLES, type Pole } from '../../api/memberTypes';
import { Field } from '../../components/Field';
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

type TextKey =
  | 'first_name'
  | 'last_name'
  | 'display_name'
  | 'pronouns'
  | 'personal_email'
  | 'phone'
  | 'birth_date';

const INPUTS: {
  key: TextKey;
  type: string;
  autoComplete: string;
  max?: number;
  private?: boolean;
}[] = [
  { key: 'first_name', type: 'text', autoComplete: 'off', max: 64 },
  { key: 'last_name', type: 'text', autoComplete: 'off', max: 64 },
  { key: 'display_name', type: 'text', autoComplete: 'off', max: 64 },
  { key: 'pronouns', type: 'text', autoComplete: 'off', max: 32 },
  { key: 'personal_email', type: 'email', autoComplete: 'off', private: true },
  { key: 'phone', type: 'tel', autoComplete: 'off', max: 24, private: true },
  { key: 'birth_date', type: 'date', autoComplete: 'off', private: true },
];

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
  const toggle = <T,>(list: T[], v: T) =>
    list.includes(v) ? list.filter((x) => x !== v) : [...list, v];
  const names = mode !== 'self';

  return (
    <>
      <div className="form-grid">
        {INPUTS.filter((i) => names || !i.key.endsWith('_name') || i.key === 'display_name')
          .filter((i) => showPrivate || !i.private)
          .map((i) => (
            <Field
              key={i.key}
              name={i.key}
              label={t(`members.fields.${i.key}`)}
              error={errors[i.key]}
              required={names && (i.key === 'first_name' || i.key === 'last_name')}
            >
              {(a11y) => (
                <input
                  {...a11y}
                  className="input"
                  type={i.type}
                  autoComplete={i.autoComplete}
                  maxLength={i.max}
                  required={names && (i.key === 'first_name' || i.key === 'last_name')}
                  value={values[i.key]}
                  onChange={(e) => set(i.key, e.target.value)}
                />
              )}
            </Field>
          ))}
        <Field name="locale" label={t('members.fields.locale')} error={errors.locale}>
          {(a11y) => (
            <select
              {...a11y}
              className="input"
              value={values.locale}
              onChange={(e) => set('locale', e.target.value as MemberValues['locale'])}
            >
              <option value="">{t('members.filters.default')}</option>
              <option value="fr">{t('prefs.fr')}</option>
              <option value="en">{t('prefs.en')}</option>
            </select>
          )}
        </Field>
        {mode === 'create' && (
          <Field name="status" label={t('members.fields.status')} error={errors.status}>
            {(a11y) => (
              <select
                {...a11y}
                className="input"
                value={values.status}
                onChange={(e) => set('status', e.target.value)}
              >
                <option value="">{t('members.filters.default')}</option>
                {statuses.data?.map((s) => (
                  <option key={s.key} value={s.key}>
                    {statusLabel(statuses.data, s.key, i18n.language)}
                  </option>
                ))}
              </select>
            )}
          </Field>
        )}
      </div>
      {names && (
        <>
          <fieldset>
            <legend>{t('members.fields.poles')}</legend>
            <div className="checks">
              {POLES.map((p: Pole) => (
                <label key={p}>
                  <input
                    type="checkbox"
                    checked={values.poles.includes(p)}
                    onChange={() => set('poles', toggle(values.poles, p))}
                  />
                  {t(`members.poles.${p}`)}
                </label>
              ))}
            </div>
          </fieldset>
          <fieldset>
            <legend>{t('members.fields.sites')}</legend>
            <div className="checks">
              {sites.data?.map((s) => (
                <label key={s.id}>
                  <input
                    type="checkbox"
                    checked={values.site_ids.includes(s.id)}
                    onChange={() => set('site_ids', toggle(values.site_ids, s.id))}
                  />
                  {s.name}
                </label>
              ))}
            </div>
            {errors.site_ids && <p className="field-error">{t('validation.site')}</p>}
          </fieldset>
        </>
      )}
    </>
  );
}
