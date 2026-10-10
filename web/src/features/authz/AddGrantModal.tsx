import { Button } from '@ui/base/buttons/button';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import type { CatalogPermission, Grant } from '../../api/authzTypes';
import type { Site } from '../../api/types';
import { SelectField, TextInput } from '../../components/form/fields';
import { AppModal } from '../../components/overlay/AppModal';
import { type GrantLevel, type GrantScope, grantResource, validateScope } from '../../lib/arn';
import { groupByService } from './queries';

const ANY = '__any';

export interface AddGrantModalProps {
  permissions: CatalogPermission[];
  sites: Site[];
  onAdd: (grant: Grant) => void;
  onClose: () => void;
}

/**
 * Picks a permission and its scope (organisation, site or one resource) and previews the ARN.
 * Not a `<form>`: it may open over another form modal (API key creation).
 */
export function AddGrantModal({ permissions, sites, onAdd, onClose }: AddGrantModalProps) {
  const { t } = useTranslation();
  const [permission, setPermission] = useState('');
  const [scope, setScope] = useState<GrantScope>({ level: 'organization' });
  const [errors, setErrors] = useState<Record<string, string>>({});
  const serviceLabel = (service: string) =>
    t(`grants.services.${service}` as 'grants.services.members', { defaultValue: service });

  function add() {
    const found: Record<string, string> = {};
    if (!permission) found.permission = 'required';
    const invalid = validateScope(scope);
    if (invalid === 'site') found.site = invalid;
    else if (invalid) found.id = invalid;
    setErrors(found);
    if (Object.keys(found).length === 0) {
      onAdd({ permission, resource: grantResource(permission, scope) });
    }
  }

  return (
    <AppModal
      isOpen
      onOpenChange={(open) => !open && onClose()}
      title={t('grants.add')}
      description={t('roles.grantsHint')}
      footer={
        <>
          <Button color="secondary" onPress={onClose}>
            {t('ui.modal.cancel')}
          </Button>
          <Button onPress={add}>{t('grants.addButton')}</Button>
        </>
      }
    >
      <div className="flex flex-col gap-4">
        <SelectField
          label={t('grants.permission')}
          value={permission}
          onChange={setPermission}
          options={groupByService(permissions).flatMap(([service, perms]) =>
            perms.map((p) => ({
              id: p.name,
              label: p.name,
              supportingText: serviceLabel(service),
            })),
          )}
          error={errors.permission}
          isRequired
        />
        <SelectField
          label={t('grants.scope')}
          value={scope.level}
          onChange={(level) => setScope({ ...scope, level: level as GrantLevel })}
          options={(['organization', 'site', 'resource'] as const).map((level) => ({
            id: level,
            label: t(`grants.levels.${level}`),
          }))}
        />
        {scope.level !== 'organization' && (
          <SelectField
            label={t('grants.site')}
            value={scope.site ?? (scope.level === 'resource' ? ANY : '')}
            onChange={(site) => setScope({ ...scope, site: site === ANY ? undefined : site })}
            options={[
              ...(scope.level === 'resource' ? [{ id: ANY, label: t('grants.anySite') }] : []),
              ...sites.map((s) => ({ id: s.id, label: s.name })),
            ]}
            error={errors.site}
            isRequired={scope.level === 'site'}
          />
        )}
        {scope.level === 'resource' && (
          <TextInput
            label={t('grants.resourceId')}
            value={scope.id ?? ''}
            onChange={(id) => setScope({ ...scope, id: id.trim() })}
            maxLength={128}
            error={errors.id}
            isRequired
          />
        )}
        {permission && (
          <p className="break-all rounded-lg bg-secondary px-3 py-2 font-mono text-secondary text-xs">
            {grantResource(permission, scope)}
          </p>
        )}
      </div>
    </AppModal>
  );
}
