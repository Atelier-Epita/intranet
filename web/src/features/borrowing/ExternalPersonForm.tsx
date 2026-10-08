import { useMutation } from '@tanstack/react-query';
import { type FormEvent, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createPerson, extractIdentity } from '../../api/borrowing';
import { DOCUMENT_TYPES, type DocumentType, type Person } from '../../api/borrowingTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { CameraCapture } from '../../components/CameraCapture';
import { Field } from '../../components/Field';
import { PATTERNS, pastDate } from '../../lib/forms';
import { useObjectUrl } from '../../lib/useObjectUrl';
import { useSites } from '../members/queries';

const EMPTY = { first_name: '', last_name: '', birth_date: '', email: '', phone: '' };
type Values = typeof EMPTY;

function validate(v: Values): Record<string, string> {
  const errors: Record<string, string | undefined> = {
    first_name: v.first_name.trim() ? undefined : 'required',
    last_name: v.last_name.trim() ? undefined : 'required',
    birth_date: v.birth_date ? pastDate(v.birth_date) : 'required',
    email: v.email && !PATTERNS.email.test(v.email.trim()) ? 'email' : undefined,
    phone: v.phone && !PATTERNS.phone.test(v.phone.trim()) ? 'phone' : undefined,
  };
  return Object.fromEntries(Object.entries(errors).filter(([, e]) => e)) as Record<string, string>;
}

/**
 * Registers an external borrower: ID photo (camera or file), automatic reading of CNI and
 * EPITA cards (always editable), consent notice. The photo stays in memory only.
 */
export function ExternalPersonForm({ onCreated }: { onCreated: (p: Person) => void }) {
  const { t } = useTranslation();
  const sites = useSites();
  const id = useId();
  const [docType, setDocType] = useState<DocumentType>('fr_id_card');
  const [photo, setPhoto] = useState<File | null>(null);
  const preview = useObjectUrl(photo ?? undefined);
  const [values, setValues] = useState<Values>(EMPTY);
  const [site, setSite] = useState('');
  const [consent, setConsent] = useState(false);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const siteId = site || sites.data?.[0]?.id || '';

  const extract = useMutation({
    mutationFn: (file: File) => extractIdentity(file, docType === 'other' ? 'auto' : docType),
    onSuccess: (res) =>
      setValues((v) => ({
        ...v,
        first_name: res.first_name || v.first_name,
        last_name: res.last_name || v.last_name,
        birth_date: res.birth_date || v.birth_date,
      })),
  });
  const create = useMutation({
    mutationFn: () =>
      createPerson(
        {
          first_name: values.first_name.trim(),
          last_name: values.last_name.trim(),
          birth_date: values.birth_date,
          email: values.email.trim() || undefined,
          phone: values.phone.trim() || undefined,
          document_type: docType,
          site_id: siteId,
        },
        photo ?? undefined,
      ),
    onSuccess: (person) => {
      setPhoto(null);
      setValues(EMPTY);
      onCreated(person);
    },
  });

  function onPhoto(file: File) {
    setPhoto(file);
    extract.reset();
    if (docType !== 'other') extract.mutate(file);
  }

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    const found = validate(values);
    if (!photo) found.photo = 'required';
    setErrors(found);
    if (Object.keys(found).length === 0 && consent && siteId) create.mutate();
  }

  const set = (key: keyof Values) => (value: string) => setValues({ ...values, [key]: value });
  const warnings = extract.data?.warnings ?? [];
  return (
    <form noValidate onSubmit={onSubmit} aria-label={t('borrowing.person.new')}>
      <p className="warning" role="note">
        {t('borrowing.person.consentNotice')}
      </p>
      <div className="field">
        <label htmlFor={`${id}-doc`}>{t('borrowing.person.documentType')}</label>
        <select
          id={`${id}-doc`}
          className="input"
          value={docType}
          onChange={(e) => setDocType(e.target.value as DocumentType)}
        >
          {DOCUMENT_TYPES.map((d) => (
            <option key={d} value={d}>
              {t(`borrowing.person.documents.${d}`)}
            </option>
          ))}
        </select>
        <span className="muted hint">{t(`borrowing.person.documentHints.${docType}`)}</span>
      </div>
      <CameraCapture label={t('borrowing.person.pickPhoto')} onCapture={onPhoto} />
      {errors.photo && <p className="field-error">{t('borrowing.person.photoRequired')}</p>}
      {preview && <img className="id-photo" src={preview} alt={t('borrowing.person.photoAlt')} />}
      {extract.isPending && <p role="status">{t('borrowing.person.reading')}</p>}
      {extract.isError && <ProblemAlert error={extract.error} />}
      {extract.isSuccess && (
        <div className="warning" role="status">
          <p>{t('borrowing.person.extracted')}</p>
          {warnings.length > 0 && (
            <ul>
              {warnings.map((w) => (
                <li key={w}>{t(`borrowing.person.warnings.${w}`, { defaultValue: w })}</li>
              ))}
            </ul>
          )}
        </div>
      )}
      <div className="form-grid">
        {(['first_name', 'last_name'] as const).map((key) => (
          <Field
            key={key}
            name={key}
            label={t(`borrowing.person.fields.${key}`)}
            error={errors[key]}
            required
          >
            {(a11y) => (
              <input
                {...a11y}
                className="input"
                maxLength={64}
                autoComplete="off"
                value={values[key]}
                onChange={(e) => set(key)(e.target.value)}
              />
            )}
          </Field>
        ))}
        <Field
          name="birth_date"
          label={t('borrowing.person.fields.birth_date')}
          error={errors.birth_date}
          required
        >
          {(a11y) => (
            <input
              {...a11y}
              type="date"
              className="input"
              value={values.birth_date}
              onChange={(e) => set('birth_date')(e.target.value)}
            />
          )}
        </Field>
        <Field
          name="email"
          label={t('borrowing.person.fields.email')}
          error={errors.email}
          hint={t('borrowing.person.contactHint')}
        >
          {(a11y) => (
            <input
              {...a11y}
              type="email"
              className="input"
              autoComplete="off"
              value={values.email}
              onChange={(e) => set('email')(e.target.value)}
            />
          )}
        </Field>
        <Field name="phone" label={t('borrowing.person.fields.phone')} error={errors.phone}>
          {(a11y) => (
            <input
              {...a11y}
              type="tel"
              className="input"
              autoComplete="off"
              value={values.phone}
              onChange={(e) => set('phone')(e.target.value)}
            />
          )}
        </Field>
        <div className="field">
          <label htmlFor={`${id}-site`}>{t('inventory.fields.site')}</label>
          <select
            id={`${id}-site`}
            className="input"
            value={siteId}
            onChange={(e) => setSite(e.target.value)}
          >
            {sites.data?.map((s) => (
              <option key={s.id} value={s.id}>
                {s.name}
              </option>
            ))}
          </select>
        </div>
      </div>
      <label>
        <input type="checkbox" checked={consent} onChange={(e) => setConsent(e.target.checked)} />{' '}
        {t('borrowing.person.consent')}
      </label>
      {create.isError && <ProblemAlert error={create.error} />}
      <div className="actions">
        <button
          type="submit"
          className="button button-primary"
          disabled={!consent || create.isPending}
        >
          {t('borrowing.person.register')}
        </button>
      </div>
    </form>
  );
}
