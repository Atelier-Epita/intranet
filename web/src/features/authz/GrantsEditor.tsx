import { Button } from '@ui/base/buttons/button';
import { ButtonUtility } from '@ui/base/buttons/button-utility';
import { Checkbox } from '@ui/base/checkbox/checkbox';
import { Plus, Trash01 } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import type { CatalogPermission, Grant } from '../../api/authzTypes';
import type { Site } from '../../api/types';
import { useErrorMessage } from '../../components/form/errors';
import { StatusBadge } from '../../components/StatusBadge';
import { covers, parseGrantResource, permissionParts } from '../../lib/arn';
import { AddGrantModal } from './AddGrantModal';
import { useRangeSelect } from './useRangeSelect';

export interface GrantsEditorProps {
  value: Grant[];
  onChange: (grants: Grant[]) => void;
  /** Permissions that may be granted (already filtered by the caller). */
  permissions: CatalogPermission[];
  sites: Site[];
  /** Server field errors keyed `grants.<index>[.field]`. */
  errors?: Record<string, string>;
  readOnly?: boolean;
  /** Lets wildcards be granted. */
  wildcards?: boolean;
}

/**
 * Grants grouped by service, each scoped to the organisation, a site or one resource. New
 * grants are picked in a modal (permissions + scope selector). Rows can be ticked (shift-click
 * for a range) and removed in bulk.
 */
export function GrantsEditor({
  value,
  onChange,
  permissions,
  sites,
  errors = {},
  readOnly,
  wildcards,
}: GrantsEditorProps) {
  const { t } = useTranslation();
  const message = useErrorMessage();
  const [adding, setAdding] = useState(false);
  const key = (g: Grant) => `${g.permission}|${g.resource}`;
  const serviceOf = (g: Grant) => permissionParts(g.permission).service;
  const services = [...new Set(value.map(serviceOf))].sort();
  const { selected, toggle, clear, rangeProps } = useRangeSelect(
    services.flatMap((s) => value.filter((g) => serviceOf(g) === s).map(key)),
  );
  const serviceLabel = (service: string) =>
    service === '*'
      ? t('grants.all')
      : t(`grants.services.${service}` as 'grants.services.members', { defaultValue: service });
  const siteName = (id?: string) => sites.find((s) => s.id === id)?.name ?? id;

  function scopeText(resource: string) {
    const scope = parseGrantResource(resource);
    if (scope.level === 'organization') return t('grants.levels.organization');
    if (scope.level === 'site') return t('grants.onSite', { site: siteName(scope.site) });
    return t('grants.onResource', { id: scope.id });
  }

  return (
    <div className="flex flex-col gap-4" data-ui>
      {value.length === 0 && <p className="text-tertiary text-sm">{t('grants.empty')}</p>}
      <div className="flex flex-col gap-4" {...rangeProps}>
        {services.map((service) => (
          <section
            key={service}
            aria-label={serviceLabel(service)}
            className="ring-secondary rounded-xl ring-1"
          >
            <h4 className="border-secondary text-primary border-b px-4 py-2 text-sm font-semibold">
              {serviceLabel(service)}
            </h4>
            <ul className="divide-secondary divide-y">
              {value.map((grant, index) => {
                if (serviceOf(grant) !== service) return null;
                const error =
                  errors[`grants.${index}`] ??
                  errors[`grants.${index}.resource`] ??
                  errors[`grants.${index}.permission`];
                const given = permissions.filter((p) => covers(grant.permission, p.name));
                return (
                  <li
                    key={key(grant)}
                    className="flex flex-wrap items-center gap-x-3 gap-y-1 px-4 py-2.5"
                  >
                    {!readOnly && (
                      <Checkbox
                        aria-label={grant.permission}
                        isSelected={selected.has(key(grant))}
                        onChange={(on) => toggle(key(grant), on)}
                      />
                    )}
                    <div className="min-w-0 flex-1">
                      <code className="text-primary text-sm break-all">{grant.permission}</code>
                      <p className="text-tertiary text-xs">{scopeText(grant.resource)}</p>
                      {error && <p className="text-error-primary text-xs">{message(error)}</p>}
                    </div>
                    {given.some((p) => p.elevated) && (
                      <StatusBadge tone="warning">{t('grants.elevated')}</StatusBadge>
                    )}
                    {given.some((p) => p.sensitive) && (
                      <StatusBadge tone="error">{t('grants.sensitive')}</StatusBadge>
                    )}
                    {!readOnly && (
                      <ButtonUtility
                        size="xs"
                        color="tertiary"
                        icon={Trash01}
                        tooltip={`${t('common.remove')} ${grant.permission}`}
                        onPress={() => onChange(value.filter((_, i) => i !== index))}
                      />
                    )}
                  </li>
                );
              })}
            </ul>
          </section>
        ))}
      </div>
      {!readOnly && (
        <div className="flex flex-wrap gap-2">
          <Button color="secondary" size="sm" iconLeading={Plus} onPress={() => setAdding(true)}>
            {t('grants.add')}
          </Button>
          {selected.size > 0 && (
            <Button
              color="secondary-destructive"
              size="sm"
              iconLeading={Trash01}
              onPress={() => {
                onChange(value.filter((g) => !selected.has(key(g))));
                clear();
              }}
            >
              {t('grants.removeSelected', { count: selected.size })}
            </Button>
          )}
        </div>
      )}
      {adding && (
        <AddGrantModal
          permissions={permissions}
          sites={sites}
          wildcards={wildcards}
          onClose={() => setAdding(false)}
          onAdd={(grants) => {
            const fresh = grants.filter((n) => !value.some((g) => key(g) === key(n)));
            if (fresh.length > 0) onChange([...value, ...fresh]);
            setAdding(false);
          }}
        />
      )}
    </div>
  );
}
