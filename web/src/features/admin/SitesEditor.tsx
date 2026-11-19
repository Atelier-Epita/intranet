import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { deleteSite, putSite } from '../../api/authz';
import type { Site } from '../../api/types';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { AddressField } from '../../components/form/AddressField';
import { mergeFieldErrors } from '../../components/form/errors';
import { FormModal } from '../../components/form/FormModal';
import { TextInput } from '../../components/form/fields';
import { useConfirm } from '../../components/overlay/ConfirmDialog';
import { toast } from '../../components/toast';
import { PATTERNS } from '../../lib/forms';
import { Permissions } from '../../lib/permissions';
import { siteKeys, useSites } from '../members/queries';
import { useItemModal } from './overlays';

const EMPTY: Site = { id: '', name: '', address: '' };

/** Sites list with create / edit (modal) and delete (settings.site.manage). */
export function SitesEditor() {
  const { t } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const confirm = useConfirm();
  const sites = useSites();
  const form = useItemModal('site');
  const remove = useMutation({
    mutationFn: deleteSite,
    onSuccess: () => {
      toast.success(t('organization.siteDeleted'));
      return client.invalidateQueries({ queryKey: siteKeys.all });
    },
  });
  const manage = can(Permissions.sitesManage);
  const editing =
    form.id && form.id !== 'new' ? sites.data?.find((s) => s.id === form.id) : undefined;

  async function onDelete(s: Site) {
    const ok = await confirm({
      title: t('organization.deleteSite'),
      description: t('organization.deleteSiteConfirm', { name: s.name }),
      confirmLabel: t('common.delete'),
      destructive: true,
    });
    if (ok) remove.mutate(s.id);
  }

  const columns: Column<Site>[] = [
    { id: 'name', header: t('organization.siteName'), isRowHeader: true, cell: (s) => s.name },
    { id: 'id', header: t('organization.siteId'), cell: (s) => <code>{s.id}</code> },
    {
      id: 'address',
      header: t('organization.address'),
      hideBelow: 'md',
      cell: (s) => s.address || '—',
    },
  ];

  return (
    <section aria-labelledby="sites-title" className="flex flex-col gap-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h2 id="sites-title" className="font-semibold text-lg text-primary">
          {t('organization.sites')}
        </h2>
        {manage && (
          <Button size="sm" iconLeading={Plus} onPress={() => form.open({ item: 'new' })}>
            {t('organization.addSite')}
          </Button>
        )}
      </div>
      {remove.isError && <ProblemAlert error={remove.error} />}
      <DataTable
        label={t('organization.sites')}
        columns={columns}
        rows={sites.data}
        getRowId={(s) => s.id}
        isLoading={sites.isPending}
        error={sites.error}
        onRetry={() => sites.refetch()}
        rowActions={
          manage
            ? (s) => [
                { id: 'edit', label: t('common.edit'), onAction: () => form.open({ item: s.id }) },
                {
                  id: 'delete',
                  label: t('common.delete'),
                  destructive: true,
                  onAction: () => void onDelete(s),
                },
              ]
            : undefined
        }
      />
      {manage && form.isOpen && (form.id === 'new' || editing) && (
        <SiteFormModal key={form.id} site={editing} onClose={form.close} />
      )}
    </section>
  );
}

/** Client-side validation of a site. */
export function validateSite(site: Site): Record<string, string> {
  const found: Record<string, string> = {};
  if (!PATTERNS.site.test(site.id)) found.id = 'site';
  if (!site.name.trim()) found.name = 'required';
  else if (site.name.length > 200) found.name = 'max';
  if (site.address.length > 500) found.address = 'max';
  return found;
}

function SiteFormModal({ site: initial, onClose }: { site?: Site; onClose: () => void }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const [site, setSite] = useState(initial ?? EMPTY);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const mutation = useMutation({
    mutationFn: () => putSite({ ...site, name: site.name.trim(), address: site.address.trim() }),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: siteKeys.all });
      toast.success(t('common.saved'));
      onClose();
    },
  });
  const fieldErrors = mergeFieldErrors(errors, mutation.error);

  function submit() {
    const found = validateSite(site);
    setErrors(found);
    if (Object.keys(found).length === 0) mutation.mutate();
  }

  return (
    <FormModal
      isOpen
      onOpenChange={(open) => !open && onClose()}
      title={initial ? t('organization.editSite') : t('organization.addSite')}
      onSubmit={submit}
      isSubmitting={mutation.isPending}
      error={mutation.error}
    >
      <TextInput
        label={t('organization.siteId')}
        hint={t('organization.siteIdHint')}
        value={site.id}
        onChange={(id) => setSite({ ...site, id })}
        maxLength={64}
        isDisabled={Boolean(initial)}
        error={fieldErrors.id}
        isRequired
      />
      <TextInput
        label={t('organization.siteName')}
        value={site.name}
        onChange={(name) => setSite({ ...site, name })}
        maxLength={200}
        error={fieldErrors.name}
        isRequired
      />
      <AddressField
        label={t('organization.address')}
        value={site.address}
        onChange={(address) => setSite({ ...site, address })}
        maxLength={500}
        error={fieldErrors.address}
      />
    </FormModal>
  );
}
