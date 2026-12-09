import { Button } from '@ui/base/buttons/button';
import { Checkbox } from '@ui/base/checkbox/checkbox';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import type { CatalogPermission, Grant } from '../../api/authzTypes';
import type { Site } from '../../api/types';
import { useErrorMessage } from '../../components/form/errors';
import { SelectField, TextInput } from '../../components/form/fields';
import { AppModal } from '../../components/overlay/AppModal';
import { type GrantLevel, type GrantScope, grantResource, validateScope } from '../../lib/arn';
import { groupByService } from './queries';
import { useRangeSelect } from './useRangeSelect';

const ANY = '__any';

export interface AddGrantModalProps {
  permissions: CatalogPermission[];
  sites: Site[];
  onAdd: (grants: Grant[]) => void;
  onClose: () => void;
}

/**
 * Picks permissions (shift-click selects a range) and their shared scope (organisation, site or
 * one resource) and previews the ARNs. Not a `<form>`: it may open over another form modal (API
 * key creation).
 */
export function AddGrantModal({ permissions, sites, onAdd, onClose }: AddGrantModalProps) {
  const { t } = useTranslation();
  const message = useErrorMessage();
  const groups = groupByService(permissions);
  const { selected, toggle, rangeProps } = useRangeSelect(
    groups.flatMap(([, perms]) => perms.map((p) => p.name)),
  );
  const [scope, setScope] = useState<GrantScope>({ level: 'organization' });
  const [errors, setErrors] = useState<Record<string, string>>({});
  const serviceLabel = (service: string) =>
    t(`grants.services.${service}` as 'grants.services.members', { defaultValue: service });

  const chosen = groups
    .flatMap(([, perms]) => perms.map((p) => p.name))
    .filter((n) => selected.has(n));

  function add() {
    const found: Record<string, string> = {};
    if (selected.size === 0) found.permission = 'required';
    const invalid = validateScope(scope);
    if (invalid === 'site') found.site = invalid;
    else if (invalid) found.id = invalid;
    setErrors(found);
    if (Object.keys(found).length === 0) {
      onAdd(
        chosen.map((permission) => ({ permission, resource: grantResource(permission, scope) })),
      );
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
        <fieldset className="flex flex-col gap-2">
          <legend className="font-medium text-secondary text-sm">{t('grants.permission')} *</legend>
          <div
            {...rangeProps}
            className="max-h-64 overflow-y-auto rounded-lg p-3 ring-1 ring-secondary"
          >
            {groups.map(([service, perms]) => (
              <div key={service} className="mb-3 flex flex-col gap-1.5 last:mb-0">
                <p className="font-semibold text-tertiary text-xs">{serviceLabel(service)}</p>
                {perms.map((p) => (
                  <Checkbox
                    key={p.name}
                    label={p.name}
                    isSelected={selected.has(p.name)}
                    onChange={(on) => toggle(p.name, on)}
                  />
                ))}
              </div>
            ))}
          </div>
          <p className="text-tertiary text-xs">{t('grants.shiftHint')}</p>
          {errors.permission && (
            <p className="text-error-primary text-xs">{message(errors.permission)}</p>
          )}
        </fieldset>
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
        {chosen.length > 0 && (
          <ul className="max-h-32 overflow-y-auto break-all rounded-lg bg-secondary px-3 py-2 font-mono text-secondary text-xs">
            {chosen.map((permission) => (
              <li key={permission}>{grantResource(permission, scope)}</li>
            ))}
          </ul>
        )}
      </div>
    </AppModal>
  );
}
