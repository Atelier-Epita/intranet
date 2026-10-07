import type { ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import type { ApiKey } from '../../api/authzTypes';
import { formatDateTime } from '../../lib/dates';

/** Lifecycle state of a key. */
export function keyState(key: ApiKey, now = Date.now()): 'active' | 'revoked' | 'expired' {
  if (key.revoked_at) return 'revoked';
  if (key.expires_at && Date.parse(key.expires_at) <= now) return 'expired';
  return 'active';
}

export interface ApiKeyTableProps {
  keys: ApiKey[];
  /** Show the owner column (administration list). */
  showOwner?: boolean;
  actions?: (key: ApiKey) => ReactNode;
}

/** API keys with prefix, scopes, restrictions and usage. */
export function ApiKeyTable({ keys, showOwner, actions }: ApiKeyTableProps) {
  const { t, i18n } = useTranslation();
  if (keys.length === 0) return <p className="muted">{t('apiKeys.empty')}</p>;
  return (
    <div className="table-wrap">
      <table className="table">
        <thead>
          <tr>
            <th scope="col">{t('apiKeys.name')}</th>
            {showOwner && <th scope="col">{t('apiKeys.owner')}</th>}
            <th scope="col">{t('apiKeys.prefix')}</th>
            <th scope="col">{t('apiKeys.scopes')}</th>
            <th scope="col">{t('apiKeys.cidrs')}</th>
            <th scope="col">{t('apiKeys.expiresAt')}</th>
            <th scope="col">{t('apiKeys.lastUsed')}</th>
            <th scope="col">{t('apiKeys.state')}</th>
            {actions && <th scope="col">{t('common.actions')}</th>}
          </tr>
        </thead>
        <tbody>
          {keys.map((k) => {
            const state = keyState(k);
            return (
              <tr key={k.id}>
                <td>{k.name}</td>
                {showOwner && (
                  <td>
                    {t(`apiKeys.owners.${k.owner_kind}`)} <code>{k.owner_id}</code>
                  </td>
                )}
                <td>
                  <code>atl_{k.prefix}_…</code>
                </td>
                <td>
                  {(k.grants ?? []).length === 0
                    ? t('apiKeys.noScope')
                    : (k.grants ?? []).map((g) => (
                        <code key={`${g.permission}|${g.resource}`} className="hint">
                          {g.permission}{' '}
                        </code>
                      ))}
                </td>
                <td>{(k.allowed_cidrs ?? []).join(', ') || t('apiKeys.anyIp')}</td>
                <td>
                  {k.expires_at ? formatDateTime(k.expires_at, i18n.language) : t('apiKeys.never')}
                </td>
                <td>{k.last_used_at ? formatDateTime(k.last_used_at, i18n.language) : '—'}</td>
                <td>
                  <span className={state === 'active' ? 'badge' : 'badge badge-danger'}>
                    {t(`apiKeys.states.${state}`)}
                  </span>
                </td>
                {actions && <td>{state === 'active' ? actions(k) : null}</td>}
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}
