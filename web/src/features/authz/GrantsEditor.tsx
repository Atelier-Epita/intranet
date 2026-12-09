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
import { parseGrantResource, permissionParts } from '../../lib/arn';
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
}: GrantsEditorProps) {
  const { t } = useTranslation();
  const message = useErrorMessage();
  const [adding, setAdding] = useState(false);
  const flags = new Map(permissions.map((p) => [p.name, p]));
  const indexed = value.map((grant, index) => ({ grant, index }));
  const services = [...new Set(value.map((g) => permissionParts(g.permission).service))].sort();
  const key = (g: Grant) => `${g.permission}|${g.resource}`;
  const { selected, toggle, clear, rangeProps } = useRangeSelect(
    services.flatMap((s) =>
      value.filter((g) => permissionParts(g.permission).service === s).map(key),
    ),
  );
  const siteName = (id?: string) => sites.find((s) => s.id === id)?.name ?? id;

  function scopeText(resource: string) {
    const scope = parseGrantResource(resource);
    if (scope.level === 'organization') return t('grants.levels.organization');
    if (scope.level === 'site') return t('grants.onSite', { site: siteName(scope.site) });
    return t('grants.onResource', { id: scope.id });
  }

  return (
    <div className="flex flex-col gap-4" data-ui>
      {value.length === 0 && <p className="text-sm text-tertiary">{t('grants.empty')}</p>}
      <div className="flex flex-col gap-4" {...rangeProps}>
        {services.map((service) => (
          <section
            key={service}
            aria-label={t(`grants.services.${service}` as 'grants.services.members', {
              defaultValue: service,
            })}
            className="rounded-xl ring-1 ring-secondary"
          >
            <h4 className="border-secondary border-b px-4 py-2 font-semibold text-primary text-sm">
              {t(`grants.services.${service}` as 'grants.services.members', {
                defaultValue: service,
              })}
            </h4>
            <ul className="divide-y divide-secondary">
              {indexed
                .filter(({ grant }) => permissionParts(grant.permission).service === service)
                .map(({ grant, index }) => {
                  const error =
                    errors[`grants.${index}`] ??
                    errors[`grants.${index}.resource`] ??
                    errors[`grants.${index}.permission`];
                  const flag = flags.get(grant.permission);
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
                        <code className="break-all text-primary text-sm">{grant.permission}</code>
                        <p className="text-tertiary text-xs">{scopeText(grant.resource)}</p>
                        {error && <p className="text-error-primary text-xs">{message(error)}</p>}
                      </div>
                      {flag?.elevated && (
                        <StatusBadge tone="warning">{t('grants.elevated')}</StatusBadge>
                      )}
                      {flag?.sensitive && (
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
