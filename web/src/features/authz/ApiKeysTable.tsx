import { useTranslation } from 'react-i18next';
import type { ApiKey } from '../../api/authzTypes';
import { type Column, DataTable, type DataTableProps } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { StatusBadge } from '../../components/StatusBadge';
import { formatDateTime } from '../../lib/dates';
import { KEY_STATE_TONES, keyState } from './apiKeys';

export interface ApiKeysTableProps
  extends Pick<
    DataTableProps<ApiKey>,
    'rows' | 'isLoading' | 'error' | 'onRetry' | 'rowActions' | 'pagination' | 'header'
  > {
  /** Show the owner column (administration list). */
  showOwner?: boolean;
}

/** API keys with prefix, scopes, restrictions, expiry, usage and state. */
export function ApiKeysTable({ showOwner, ...props }: ApiKeysTableProps) {
  const { t, i18n } = useTranslation();
  const date = (iso?: string) => (iso ? formatDateTime(iso, i18n.language) : undefined);
  const columns: Column<ApiKey>[] = [
    { id: 'name', header: t('apiKeys.name'), isRowHeader: true, cell: (k) => k.name },
    ...(showOwner
      ? [
          {
            id: 'owner',
            header: t('apiKeys.owner'),
            hideBelow: 'md' as const,
            cell: (k: ApiKey) => (
              <span className="flex flex-col">
                <span>{t(`apiKeys.owners.${k.owner_kind}`)}</span>
                <code className="text-tertiary text-xs">{k.owner_id}</code>
              </span>
            ),
          },
        ]
      : []),
    {
      id: 'prefix',
      header: t('apiKeys.prefix'),
      hideBelow: 'sm',
      cell: (k) => <code>atl_{k.prefix}_…</code>,
    },
    {
      id: 'scopes',
      header: t('apiKeys.scopes'),
      hideBelow: 'lg',
      cell: (k) =>
        (k.grants ?? []).length === 0 ? (
          t('apiKeys.noScope')
        ) : (
          <span className="flex max-w-72 flex-wrap gap-1">
            {(k.grants ?? []).map((g) => (
              <StatusBadge key={`${g.permission}|${g.resource}`} dot={false}>
                {g.permission}
              </StatusBadge>
            ))}
          </span>
        ),
    },
    {
      id: 'cidrs',
      header: t('apiKeys.cidrs'),
      hideBelow: 'xl',
      cell: (k) => (k.allowed_cidrs ?? []).join(', ') || t('apiKeys.anyIp'),
    },
    {
      id: 'expires',
      header: t('apiKeys.expiresAt'),
      hideBelow: 'md',
      cell: (k) => date(k.expires_at) ?? t('apiKeys.never'),
    },
    {
      id: 'used',
      header: t('apiKeys.lastUsed'),
      hideBelow: 'xl',
      cell: (k) => date(k.last_used_at) ?? '—',
    },
    {
      id: 'state',
      header: t('apiKeys.state'),
      cell: (k) => {
        const state = keyState(k);
        return (
          <StatusBadge tone={KEY_STATE_TONES[state]}>{t(`apiKeys.states.${state}`)}</StatusBadge>
        );
      },
    },
  ];
  const { rowActions } = props;
  return (
    <DataTable
      {...props}
      label={t('apiKeys.title')}
      columns={columns}
      getRowId={(k) => k.id}
      empty={<EmptyState compact title={t('apiKeys.empty')} />}
      rowActions={rowActions ? (k) => (keyState(k) === 'active' ? rowActions(k) : []) : undefined}
    />
  );
}
