import { Button } from '@ui/base/buttons/button';
import { Checkbox } from '@ui/base/checkbox/checkbox';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import type { CatalogPermission, Grant } from '../../api/authzTypes';
import type { Site } from '../../api/types';
import { useErrorMessage } from '../../components/form/errors';
import { SelectField, TextInput } from '../../components/form/fields';
import { AppModal } from '../../components/overlay/AppModal';
import {
  covers,
  type GrantLevel,
  type GrantScope,
  grantResource,
  validateScope,
} from '../../lib/arn';
import { groupByService } from './queries';
import { useRangeSelect } from './useRangeSelect';

const ANY = '__any';

export interface AddGrantModalProps {
  permissions: CatalogPermission[];
  sites: Site[];
  /** Offers "all permissions" and "all permissions of the service", future ones included. */
  wildcards?: boolean;
  onAdd: (grants: Grant[]) => void;
  onClose: () => void;
}

/**
 * Picks permissions (shift-click selects a range) and their shared scope (organisation, site or
 * one resource) and previews the ARNs. Not a `<form>`: it may open over another form modal (API
 * key creation).
 */
export function AddGrantModal({
  permissions,
  sites,
  wildcards,
  onAdd,
  onClose,
}: AddGrantModalProps) {
  const { t } = useTranslation();
  const message = useErrorMessage();
  const groups = groupByService(permissions);
  const names = groups.flatMap(([, perms]) => perms.map((p) => p.name));
  const { selected, toggle, rangeProps } = useRangeSelect(names);
  // Apart from the range selection, which must not pick a wildcard on its way.
  const [wide, setWide] = useState<string[]>([]);
  const covered = (name: string) => wide.some((w) => w !== name && covers(w, name));
  const chosen = [...wide, ...names.filter((name) => selected.has(name))].filter(
    (name) => !covered(name),
  );
  const [picked, setScope] = useState<GrantScope>({ level: 'organization' });
  const levels: GrantLevel[] =
    wide.length > 0 ? ['organization', 'site'] : ['organization', 'site', 'resource'];
  const scope: GrantScope = levels.includes(picked.level) ? picked : { level: 'organization' };
  const [errors, setErrors] = useState<Record<string, string>>({});
  const serviceLabel = (service: string) =>
    t(`grants.services.${service}` as 'grants.services.members', { defaultValue: service });

  const wildcard = (name: string, label: string) => (
    <Checkbox
      label={label}
      isSelected={wide.includes(name) || covered(name)}
      isDisabled={covered(name)}
      onChange={(on) => setWide(on ? [...wide, name] : wide.filter((w) => w !== name))}
    />
  );

  function add() {
    const found: Record<string, string> = {};
    if (chosen.length === 0) found.permission = 'required';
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
      onClose={onClose}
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
          <legend className="text-secondary text-sm font-medium">{t('grants.permission')} *</legend>
          <div
            {...rangeProps}
            className="ring-secondary max-h-64 overflow-y-auto rounded-lg p-3 ring-1"
          >
            {wildcards && <div className="mb-3">{wildcard('*', t('grants.all'))}</div>}
            {groups.map(([service, perms]) => (
              <div key={service} className="mb-3 flex flex-col gap-1.5 last:mb-0">
                <p className="text-tertiary text-xs font-semibold">{serviceLabel(service)}</p>
                {wildcards &&
                  wildcard(`${service}.*`, t('grants.allOf', { service: serviceLabel(service) }))}
                {perms.map((p) => (
                  <Checkbox
                    key={p.name}
                    label={p.name}
                    isSelected={selected.has(p.name) || covered(p.name)}
                    isDisabled={covered(p.name)}
                    onChange={(on) => toggle(p.name, on)}
                  />
                ))}
              </div>
            ))}
          </div>
          <p className="text-tertiary text-xs">{t('grants.shiftHint')}</p>
          {wide.length > 0 && (
            <p className="text-warning-primary text-xs">{t('grants.wildcardHint')}</p>
          )}
          {errors.permission && (
            <p className="text-error-primary text-xs">{message(errors.permission)}</p>
          )}
        </fieldset>
        <SelectField
          label={t('grants.scope')}
          value={scope.level}
          onChange={(level) => setScope({ ...scope, level: level as GrantLevel })}
          options={levels.map((level) => ({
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
          <ul className="bg-secondary text-secondary max-h-32 overflow-y-auto rounded-lg px-3 py-2 font-mono text-xs break-all">
            {chosen.map((permission) => (
              <li key={permission}>{grantResource(permission, scope)}</li>
            ))}
          </ul>
        )}
      </div>
    </AppModal>
  );
}
