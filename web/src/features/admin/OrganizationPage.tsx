import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { getOrganization, putOrganization } from '../../api/authz';
import type { Organization } from '../../api/authzTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { Field } from '../../components/Field';
import { PATTERNS, serverFieldErrors } from '../../lib/forms';
import { Permissions } from '../../lib/permissions';
import { authzKeys } from '../authz/queries';
import { SitesEditor } from './SitesEditor';

const FIELDS: { key: keyof Organization; type: string; multiline?: boolean }[] = [
  { key: 'association_name', type: 'text' },
  { key: 'legal_name', type: 'text' },
  { key: 'rna', type: 'text' },
  { key: 'siret', type: 'text' },
  { key: 'address', type: 'text', multiline: true },
  { key: 'contact_email', type: 'email' },
  { key: 'publication_director', type: 'text' },
  { key: 'host_name', type: 'text' },
  { key: 'host_address', type: 'text', multiline: true },
  { key: 'host_phone', type: 'tel' },
];

/** Organisation settings (legal mentions) and sites. */
export function OrganizationPage() {
  const { t } = useTranslation();
  const { can } = useSession();
  const query = useQuery({
    queryKey: authzKeys.organization,
    queryFn: ({ signal }) => getOrganization(signal),
  });
  return (
    <section aria-labelledby="org-title">
      <h2 id="org-title">{t('admin.sections.organization')}</h2>
      <QueryState query={query} lines={6}>
        {(org) => <OrganizationForm org={org} editable={can(Permissions.organizationUpdate)} />}
      </QueryState>
      <SitesEditor />
    </section>
  );
}

function OrganizationForm({ org, editable }: { org: Organization; editable: boolean }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const [values, setValues] = useState(org);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const mutation = useMutation({
    mutationFn: () => putOrganization(values),
    onSuccess: (o) => {
      client.setQueryData(authzKeys.organization, o);
      setErrors({});
    },
    onError: (err) => setErrors(serverFieldErrors(err)),
  });

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    const found: Record<string, string> = {};
    if (!values.association_name?.trim()) found.association_name = 'required';
    if (values.contact_email && !PATTERNS.email.test(values.contact_email))
      found.contact_email = 'email';
    setErrors(found);
    if (Object.keys(found).length === 0) mutation.mutate();
  }

  return (
    <form noValidate onSubmit={onSubmit}>
      <div className="form-grid">
        {FIELDS.map((f) => (
          <Field key={f.key} name={f.key} label={t(`organization.${f.key}`)} error={errors[f.key]}>
            {(a11y) =>
              f.multiline ? (
                <textarea
                  {...a11y}
                  className="input"
                  rows={2}
                  disabled={!editable}
                  value={values[f.key] ?? ''}
                  onChange={(e) => setValues({ ...values, [f.key]: e.target.value })}
                />
              ) : (
                <input
                  {...a11y}
                  className="input"
                  type={f.type}
                  disabled={!editable}
                  value={values[f.key] ?? ''}
                  onChange={(e) => setValues({ ...values, [f.key]: e.target.value })}
                />
              )
            }
          </Field>
        ))}
      </div>
      {mutation.isError && <ProblemAlert error={mutation.error} />}
      {mutation.isSuccess && <p role="status">{t('common.saved')}</p>}
      {editable && (
        <button type="submit" className="button button-primary" disabled={mutation.isPending}>
          {t('common.save')}
        </button>
      )}
    </form>
  );
}
