import { type FormEvent, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import type { CatalogPermission, Grant } from '../../api/authzTypes';
import type { Site } from '../../api/types';
import {
  type GrantLevel,
  type GrantScope,
  grantResource,
  parseGrantResource,
  permissionParts,
  validateScope,
} from '../../lib/arn';
import { groupByService } from './queries';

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

/** Edits a list of grants, grouped by service, each scoped to the organisation, a site or a resource. */
export function GrantsEditor({
  value,
  onChange,
  permissions,
  sites,
  errors = {},
  readOnly,
}: GrantsEditorProps) {
  const { t } = useTranslation();
  const flags = new Map(permissions.map((p) => [p.name, p]));
  const indexed = value.map((grant, index) => ({ grant, index }));
  const services = [...new Set(value.map((g) => permissionParts(g.permission).service))].sort();

  function scopeText(resource: string) {
    const scope = parseGrantResource(resource);
    if (scope.level === 'organization') return t('grants.levels.organization');
    if (scope.level === 'site') return t('grants.onSite', { site: scope.site });
    return t('grants.onResource', { id: scope.id });
  }

  return (
    <div>
      {value.length === 0 && <p className="muted">{t('grants.empty')}</p>}
      {services.map((service) => (
        <fieldset key={service}>
          <legend>{t(`grants.services.${service}`, { defaultValue: service })}</legend>
          <ul>
            {indexed
              .filter(({ grant }) => permissionParts(grant.permission).service === service)
              .map(({ grant, index }) => {
                const error =
                  errors[`grants.${index}`] ??
                  errors[`grants.${index}.resource`] ??
                  errors[`grants.${index}.permission`];
                return (
                  <li key={`${grant.permission}|${grant.resource}`}>
                    <code>{grant.permission}</code> — {scopeText(grant.resource)}{' '}
                    {flags.get(grant.permission)?.elevated && (
                      <span className="badge">{t('grants.elevated')}</span>
                    )}{' '}
                    {flags.get(grant.permission)?.sensitive && (
                      <span className="badge">{t('grants.sensitive')}</span>
                    )}{' '}
                    {!readOnly && (
                      <button
                        type="button"
                        className="button button-small"
                        onClick={() => onChange(value.filter((_, i) => i !== index))}
                      >
                        {t('common.remove')}
                        <span className="visually-hidden"> {grant.permission}</span>
                      </button>
                    )}
                    {error && (
                      <span className="field-error">
                        {' '}
                        {t(`validation.${error}`, { defaultValue: t('validation.invalid') })}
                      </span>
                    )}
                  </li>
                );
              })}
          </ul>
        </fieldset>
      ))}
      {!readOnly && (
        <AddGrant permissions={permissions} sites={sites} value={value} onChange={onChange} />
      )}
    </div>
  );
}

function AddGrant({
  permissions,
  sites,
  value,
  onChange,
}: Omit<GrantsEditorProps, 'errors' | 'readOnly'>) {
  const { t } = useTranslation();
  const id = useId();
  const [permission, setPermission] = useState('');
  const [scope, setScope] = useState<GrantScope>({ level: 'organization' });
  const [error, setError] = useState<string | undefined>();

  function add(e: FormEvent) {
    e.preventDefault();
    if (!permission) return setError('required');
    const invalid = validateScope(scope);
    if (invalid) return setError(invalid);
    const grant = { permission, resource: grantResource(permission, scope) };
    if (!value.some((g) => g.permission === grant.permission && g.resource === grant.resource)) {
      onChange([...value, grant]);
    }
    setError(undefined);
    setPermission('');
  }

  return (
    <fieldset>
      <legend>{t('grants.add')}</legend>
      <div className="toolbar">
        <div className="field">
          <label htmlFor={`${id}-perm`}>{t('grants.permission')}</label>
          <select
            id={`${id}-perm`}
            className="input"
            value={permission}
            onChange={(e) => setPermission(e.target.value)}
          >
            <option value="">{t('members.bulk.choose')}</option>
            {groupByService(permissions).map(([service, perms]) => (
              <optgroup
                key={service}
                label={t(`grants.services.${service}`, { defaultValue: service })}
              >
                {perms.map((p) => (
                  <option key={p.name} value={p.name}>
                    {p.name}
                  </option>
                ))}
              </optgroup>
            ))}
          </select>
        </div>
        <div className="field">
          <label htmlFor={`${id}-level`}>{t('grants.scope')}</label>
          <select
            id={`${id}-level`}
            className="input"
            value={scope.level}
            onChange={(e) => setScope({ ...scope, level: e.target.value as GrantLevel })}
          >
            {(['organization', 'site', 'resource'] as const).map((level) => (
              <option key={level} value={level}>
                {t(`grants.levels.${level}`)}
              </option>
            ))}
          </select>
        </div>
        {scope.level !== 'organization' && (
          <div className="field">
            <label htmlFor={`${id}-site`}>{t('grants.site')}</label>
            <select
              id={`${id}-site`}
              className="input"
              value={scope.site ?? ''}
              onChange={(e) => setScope({ ...scope, site: e.target.value || undefined })}
            >
              {scope.level === 'resource' && <option value="">{t('grants.anySite')}</option>}
              {scope.level === 'site' && <option value="">{t('members.bulk.choose')}</option>}
              {sites.map((s) => (
                <option key={s.id} value={s.id}>
                  {s.name}
                </option>
              ))}
            </select>
          </div>
        )}
        {scope.level === 'resource' && (
          <div className="field">
            <label htmlFor={`${id}-res`}>{t('grants.resourceId')}</label>
            <input
              id={`${id}-res`}
              className="input"
              maxLength={128}
              value={scope.id ?? ''}
              onChange={(e) => setScope({ ...scope, id: e.target.value.trim() })}
            />
          </div>
        )}
        <button type="button" className="button" onClick={add}>
          {t('grants.addButton')}
        </button>
      </div>
      {permission && (
        <p className="muted hint">
          <code>{grantResource(permission, scope)}</code>
        </p>
      )}
      {error && (
        <p className="field-error" role="alert">
          {t(`validation.${error}`, { defaultValue: t('validation.invalid') })}
        </p>
      )}
    </fieldset>
  );
}
