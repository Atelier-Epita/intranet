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
import { FormModal } from '../../components/form/FormModal';
import { TextInput } from '../../components/form/fields';
import { useFormSave } from '../../components/form/useFormSave';
import { PATTERNS } from '../../lib/forms';
import { Permissions } from '../../lib/permissions';
import { siteKeys, useSites } from '../members/queries';
import { useItemEditor } from './useItemEditor';

const EMPTY: Site = { id: '', name: '', address: '' };

/** Sites list with create / edit (modal) and delete (settings.site.manage). */
export function SitesEditor() {
  const { t } = useTranslation();
  const { can } = useSession();
  const sites = useSites();
  const manage = can(Permissions.sitesManage);
  const editor = useItemEditor<Site>({
    name: 'site',
    rows: sites.data,
    remove: deleteSite,
    queryKey: siteKeys.all,
    texts: (s) => ({
      title: t('organization.deleteSite'),
      description: t('organization.deleteSiteConfirm', { name: s.name }),
      deleted: t('organization.siteDeleted'),
    }),
  });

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
        <h2 id="sites-title" className="text-primary text-lg font-semibold">
          {t('organization.sites')}
        </h2>
        {manage && (
          <Button size="sm" iconLeading={Plus} onPress={editor.add}>
            {t('organization.addSite')}
          </Button>
        )}
      </div>
      {editor.removeError && <ProblemAlert error={editor.removeError} />}
      <DataTable
        label={t('organization.sites')}
        columns={columns}
        query={sites}
        getRowId={(s) => s.id}
        rowActions={manage ? editor.rowActions : undefined}
      />
      {manage && editor.form && (
        <SiteFormModal
          key={editor.form.key}
          site={editor.form.item}
          onClose={editor.form.onClose}
        />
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
  const [site, setSite] = useState(initial ?? EMPTY);
  const { errors, modal } = useFormSave({
    validate: () => ({ input: site, errors: validateSite(site) }),
    save: (s) => putSite({ ...s, name: s.name.trim(), address: s.address.trim() }),
    invalidate: [siteKeys.all],
    onSaved: onClose,
  });

  return (
    <FormModal
      {...modal}
      onClose={onClose}
      title={initial ? t('organization.editSite') : t('organization.addSite')}
    >
      <TextInput
        label={t('organization.siteId')}
        hint={t('organization.siteIdHint')}
        value={site.id}
        onChange={(id) => setSite({ ...site, id })}
        maxLength={64}
        isDisabled={Boolean(initial)}
        error={errors.id}
        isRequired
      />
      <TextInput
        label={t('organization.siteName')}
        value={site.name}
        onChange={(name) => setSite({ ...site, name })}
        maxLength={200}
        error={errors.name}
        isRequired
      />
      <AddressField
        label={t('organization.address')}
        value={site.address}
        onChange={(address) => setSite({ ...site, address })}
        maxLength={500}
        error={errors.address}
      />
    </FormModal>
  );
}
