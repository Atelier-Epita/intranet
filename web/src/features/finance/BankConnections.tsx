import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import {
  type Connection,
  deleteConnection,
  listConnections,
  reconnectConnection,
  syncConnection,
} from '../../api/bank';
import { type Column, DataTable, type RowAction } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { useActionDialog } from '../../components/overlay/useActionDialog';
import { toast } from '../../components/toast';
import { formatDateTime } from '../../lib/dates';
import { usePagedList } from '../../lib/usePagedList';
import { useSiteName } from '../common/SiteField';
import { BankBackfillModal } from './BankBackfillModal';
import { bankKeys } from './queries';
import { FinanceStatus } from './ui';

const NOTICE_MS = 7 * 86_400_000;

/** Consent state of a connection: expired, expiring within 7 days, or fine. */
export function consentState(c: Connection, now = Date.now()): 'expired' | 'expiring' | 'ok' {
  if (c.status === 'expired') return 'expired';
  if (!c.expires_at) return 'ok';
  const left = new Date(c.expires_at).getTime() - now;
  if (left <= 0) return 'expired';
  return left <= NOTICE_MS ? 'expiring' : 'ok';
}

/** Leaves the app for the bank consent page (separate for tests). */
export const consentRedirect = {
  go: (url: string) => window.location.assign(url),
};

/** Bank connections of the readable sites, with consent warnings, manual sync and disconnect. */
export function BankConnections({ site, manage }: { site: string; manage: boolean }) {
  const { t, i18n } = useTranslation();
  const lang = i18n.language;
  const siteName = useSiteName();
  const dialog = useActionDialog();
  const [backfilling, setBackfilling] = useState<Connection | null>(null);
  const { query, pagination } = usePagedList(
    bankKeys.list('connections'),
    { site },
    listConnections,
  );

  function sync(c: Connection) {
    dialog.ask({
      title: t('finance.bank.syncTitle', { name: c.name }),
      description: t('finance.bank.syncHelp'),
      confirmLabel: t('finance.bank.sync'),
      run: async () => {
        const res = await syncConnection(c.id);
        toast.success(t('finance.bank.synced', { accounts: res.accounts, count: res.imported }));
      },
      invalidate: bankKeys.all,
    });
  }

  function reconnect(c: Connection) {
    dialog.ask({
      title: t('finance.bank.reconnectTitle', { name: c.name }),
      description: t('finance.bank.reconnectHelp'),
      confirmLabel: t('finance.bank.reconnect'),
      run: async () => {
        const renewed = await reconnectConnection(c.id);
        if (renewed.auth_url) consentRedirect.go(renewed.auth_url);
      },
    });
  }

  const columns: Column<Connection>[] = [
    {
      id: 'name',
      header: t('finance.bank.fields.name'),
      isRowHeader: true,
      cell: (c) => (
        <span className="flex min-w-0 flex-col">
          <span className="block max-w-[max(12rem,30cqi)] truncate">{c.name}</span>
          <span className="text-tertiary text-xs">
            {t(`finance.bank.providers.${c.provider}` as 'finance.bank.providers.mock', {
              defaultValue: c.provider,
            })}
            {c.institution && ` · ${c.institution.name} (${c.institution.country})`}
          </span>
        </span>
      ),
    },
    {
      id: 'status',
      header: t('finance.fields.status'),
      cell: (c) => {
        const consent = consentState(c);
        return (
          <span className="flex flex-col items-start gap-1">
            <FinanceStatus kind="connection" status={c.status} />
            {consent === 'expiring' && c.expires_at && (
              <span className="text-warning-primary max-w-64 text-xs whitespace-normal">
                {t('finance.bank.consentExpiring', { date: formatDateTime(c.expires_at, lang) })}
              </span>
            )}
            {consent === 'expired' && c.status !== 'expired' && (
              <span className="text-error-primary max-w-64 text-xs whitespace-normal">
                {t('finance.bank.consentExpired')}
              </span>
            )}
            {c.status === 'error' && (
              <span className="text-error-primary text-xs whitespace-normal">
                {t('finance.bank.connectionError')}
              </span>
            )}
          </span>
        );
      },
    },
    {
      id: 'site',
      header: t('finance.fields.site'),
      hideBelow: 'md',
      cell: (c) => siteName(c.site_id),
    },
    {
      id: 'sync',
      header: t('finance.bank.lastSyncCol'),
      hideBelow: 'lg',
      cell: (c) => (
        <span className="whitespace-normal">
          {c.last_sync_at ? formatDateTime(c.last_sync_at, lang) : t('finance.bank.neverSynced')}
          {c.last_sync_error && (
            <span className="text-error-primary block text-xs">
              {t(`finance.bank.syncErrors.${c.last_sync_error}`)}
            </span>
          )}
        </span>
      ),
    },
  ];

  const actions = (c: Connection): RowAction[] => [
    ...(c.status === 'pending' && c.auth_url
      ? [
          {
            id: 'consent',
            label: t('finance.bank.resumeConsent'),
            onAction: () => consentRedirect.go(c.auth_url ?? ''),
          },
        ]
      : []),
    ...(c.status === 'active'
      ? [
          { id: 'sync', label: t('finance.bank.sync'), onAction: () => sync(c) },
          {
            id: 'backfill',
            label: t('finance.bank.backfill'),
            onAction: () => setBackfilling(c),
          },
        ]
      : []),
    ...(c.institution && consentState(c) !== 'ok'
      ? [
          {
            id: 'reconnect',
            label: t('finance.bank.reconnect'),
            onAction: () => reconnect(c),
          },
        ]
      : []),
    {
      id: 'disconnect',
      label: t('finance.bank.disconnect'),
      destructive: true,
      onAction: () =>
        dialog.ask({
          title: t('finance.bank.disconnect'),
          description: t('finance.bank.disconnectConfirm', { name: c.name }),
          confirmLabel: t('finance.bank.disconnect'),
          destructive: true,
          sensitive: true,
          success: t('finance.bank.disconnectedToast'),
          run: () => deleteConnection(c.id),
          invalidate: bankKeys.all,
        }),
    },
  ];

  return (
    <>
      <DataTable
        label={t('finance.bank.connections')}
        columns={columns}
        query={query}
        getRowId={(c) => c.id}
        empty={<EmptyState compact title={t('finance.bank.noConnection')} />}
        rowActions={manage ? actions : undefined}
        pagination={pagination}
      />
      {backfilling && (
        <BankBackfillModal connection={backfilling} onClose={() => setBackfilling(null)} />
      )}
      {dialog.element}
    </>
  );
}
