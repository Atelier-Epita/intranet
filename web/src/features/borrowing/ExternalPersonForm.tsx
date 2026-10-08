import { useMutation } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createPerson, extractIdentity } from '../../api/borrowing';
import { DOCUMENT_TYPES, type DocumentType, type Person } from '../../api/borrowingTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { CameraCapture } from '../../components/CameraCapture';
import { mergeFieldErrors } from '../../components/form/errors';
import { CheckboxField, SelectField, TextInput } from '../../components/form/fields';
import { Notice } from '../../components/Notice';
import { PATTERNS, pastDate } from '../../lib/forms';
import { useObjectUrl } from '../../lib/useObjectUrl';
import { SiteField } from '../common/SiteField';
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

  const set = (key: keyof Values) => (value: string) => setValues((v) => ({ ...v, [key]: value }));
  const fieldErrors = mergeFieldErrors(errors, create.error);
  const warnings = extract.data?.warnings ?? [];
  return (
    <form
      noValidate
      onSubmit={onSubmit}
      aria-label={t('borrowing.person.new')}
      className="flex flex-col gap-4"
      data-ui
    >
      <Notice tone="warning" role="note">
        {t('borrowing.person.consentNotice')}
      </Notice>
      <SelectField
        label={t('borrowing.person.documentType')}
        hint={t(`borrowing.person.documentHints.${docType}`)}
        options={DOCUMENT_TYPES.map((d) => ({
          id: d,
          label: t(`borrowing.person.documents.${d}`),
        }))}
        value={docType}
        onChange={(d) => setDocType(d as DocumentType)}
      />
      <CameraCapture label={t('borrowing.person.pickPhoto')} onCapture={onPhoto} />
      {errors.photo && (
        <p role="alert" className="text-error-primary text-sm">
          {t('borrowing.person.photoRequired')}
        </p>
      )}
      {preview && (
        <img
          className="max-h-56 w-full max-w-sm rounded-xl object-contain ring-1 ring-secondary"
          src={preview}
          alt={t('borrowing.person.photoAlt')}
        />
      )}
      {extract.isPending && (
        <p role="status" className="text-sm text-tertiary">
          {t('borrowing.person.reading')}
        </p>
      )}
      {extract.isError && <ProblemAlert error={extract.error} />}
      {extract.isSuccess && (
        <Notice tone="info" role="status">
          <p>{t('borrowing.person.extracted')}</p>
          {warnings.length > 0 && (
            <ul className="list-disc pl-5">
              {warnings.map((w) => (
                <li key={w}>{t(`borrowing.person.warnings.${w}`, { defaultValue: w })}</li>
              ))}
            </ul>
          )}
        </Notice>
      )}
      <div className="grid gap-4 sm:grid-cols-2">
        {(['first_name', 'last_name'] as const).map((key) => (
          <TextInput
            key={key}
            label={t(`borrowing.person.fields.${key}`)}
            isRequired
            maxLength={64}
            autoComplete="off"
            value={values[key]}
            error={fieldErrors[key]}
            onChange={set(key)}
          />
        ))}
        <TextInput
          label={t('borrowing.person.fields.birth_date')}
          type="date"
          isRequired
          value={values.birth_date}
          error={fieldErrors.birth_date}
          onChange={set('birth_date')}
        />
        <SiteField label={t('inventory.fields.site')} value={siteId} onChange={setSite} />
        <TextInput
          label={t('borrowing.person.fields.email')}
          type="email"
          autoComplete="off"
          hint={t('borrowing.person.contactHint')}
          value={values.email}
          error={fieldErrors.email}
          onChange={set('email')}
        />
        <TextInput
          label={t('borrowing.person.fields.phone')}
          type="tel"
          autoComplete="off"
          value={values.phone}
          error={fieldErrors.phone}
          onChange={set('phone')}
        />
      </div>
      <CheckboxField
        label={t('borrowing.person.consent')}
        checked={consent}
        onChange={setConsent}
      />
      {create.isError && <ProblemAlert error={create.error} />}
      <Button
        type="submit"
        size="md"
        className="self-start max-sm:w-full"
        isDisabled={!consent}
        isLoading={create.isPending}
      >
        {t('borrowing.person.register')}
      </Button>
    </form>
  );
}
