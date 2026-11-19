import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Edit01 } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { getOrganization, putOrganization } from '../../api/authz';
import type { Organization } from '../../api/authzTypes';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { Card } from '../../components/Card';
import { DetailList } from '../../components/DetailList';
import { AddressField } from '../../components/form/AddressField';
import { mergeFieldErrors } from '../../components/form/errors';
import { FormModal } from '../../components/form/FormModal';
import { TextInput } from '../../components/form/fields';
import { toast } from '../../components/toast';
import { PATTERNS } from '../../lib/forms';
import { Permissions } from '../../lib/permissions';
import { authzKeys } from '../authz/queries';
import { AdminHeader } from './AdminLayout';
import { useItemModal } from './overlays';
import { SitesEditor } from './SitesEditor';

const FIELDS: { key: keyof Organization; type?: 'email' | 'tel'; multiline?: boolean }[] = [
  { key: 'association_name' },
  { key: 'legal_name' },
  { key: 'rna' },
  { key: 'siret' },
  { key: 'address', multiline: true },
  { key: 'contact_email', type: 'email' },
  { key: 'publication_director' },
  { key: 'host_name' },
  { key: 'host_address', multiline: true },
  { key: 'host_phone', type: 'tel' },
];

/** Organisation settings (legal mentions, edited in a modal) and sites. */
export function OrganizationPage() {
  const { t } = useTranslation();
  const { can } = useSession();
  const form = useItemModal('organization');
  const query = useQuery({
    queryKey: authzKeys.organization,
    queryFn: ({ signal }) => getOrganization(signal),
  });
  const editable = can(Permissions.organizationUpdate);
  return (
    <section aria-labelledby="admin-organization-title" className="flex flex-col gap-6" data-ui>
      <AdminHeader section="organization" />
      <Card
        title={t('organization.legal')}
        action={
          editable && (
            <Button
              color="secondary"
              size="sm"
              iconLeading={Edit01}
              onPress={() => form.open({ item: 'legal' })}
            >
              {t('common.edit')}
            </Button>
          )
        }
      >
        <QueryState query={query} lines={6}>
          {(org) => (
            <DetailList
              items={FIELDS.map((f) => ({
                label: t(`organization.${f.key}`),
                value: org[f.key],
                wide: f.multiline,
              }))}
            />
          )}
        </QueryState>
      </Card>
      <SitesEditor />
      {editable && form.isOpen && query.data && (
        <OrganizationFormModal org={query.data} onClose={form.close} />
      )}
    </section>
  );
}

/** Client-side validation of the organisation settings. */
export function validateOrganization(v: Organization): Record<string, string> {
  const found: Record<string, string> = {};
  if (!v.association_name?.trim()) found.association_name = 'required';
  if (v.contact_email && !PATTERNS.email.test(v.contact_email)) found.contact_email = 'email';
  return found;
}

function OrganizationFormModal({ org, onClose }: { org: Organization; onClose: () => void }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const [values, setValues] = useState(org);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const mutation = useMutation({
    mutationFn: () => putOrganization(values),
    onSuccess: (o) => {
      client.setQueryData(authzKeys.organization, o);
      toast.success(t('common.saved'));
      onClose();
    },
  });
  const fieldErrors = mergeFieldErrors(errors, mutation.error);

  function submit() {
    const found = validateOrganization(values);
    setErrors(found);
    if (Object.keys(found).length === 0) mutation.mutate();
  }

  return (
    <FormModal
      isOpen
      onOpenChange={(open) => !open && onClose()}
      title={t('organization.legal')}
      size="lg"
      onSubmit={submit}
      isSubmitting={mutation.isPending}
      error={mutation.error}
    >
      <div className="grid gap-4 sm:grid-cols-2">
        {FIELDS.map((f) =>
          f.multiline ? (
            <AddressField
              key={f.key}
              className="sm:col-span-2"
              label={t(`organization.${f.key}`)}
              value={values[f.key] ?? ''}
              onChange={(v) => setValues({ ...values, [f.key]: v })}
              multiline
              error={fieldErrors[f.key]}
            />
          ) : (
            <TextInput
              key={f.key}
              label={t(`organization.${f.key}`)}
              type={f.type}
              value={values[f.key] ?? ''}
              onChange={(v) => setValues({ ...values, [f.key]: v })}
              error={fieldErrors[f.key]}
              isRequired={f.key === 'association_name'}
            />
          ),
        )}
      </div>
    </FormModal>
  );
}
