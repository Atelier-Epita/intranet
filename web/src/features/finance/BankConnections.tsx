import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { type Connection, deleteConnection, listConnections, syncConnection } from '../../api/bank';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { ConfirmAction } from '../../components/ConfirmAction';
import { Pagination } from '../../components/Pagination';
import { formatDateTime } from '../../lib/dates';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { StatusBadge } from './common';
import { bankKeys, PAGE_SIZE } from './queries';

const NOTICE_MS = 7 * 86_400_000;

/** Consent state of a connection: expired, expiring within 7 days, or fine. */
export function consentState(c: Connection, now = Date.now()): 'expired' | 'expiring' | 'ok' {
  if (c.status === 'expired') return 'expired';
  if (!c.expires_at) return 'ok';
  const left = new Date(c.expires_at).getTime() - now;
  if (left <= 0) return 'expired';
  return left <= NOTICE_MS ? 'expiring' : 'ok';
}

/** Bank connections of the readable sites, with consent warnings and manual sync. */
export function BankConnections({ site, manage }: { site: string; manage: boolean }) {
  const { t } = useTranslation();
  const pager = useCursorPagination(site);
  const query = useQuery({
    queryKey: [...bankKeys.list('connections'), site, pager.cursor],
    queryFn: ({ signal }) =>
      listConnections({ site: site || undefined, cursor: pager.cursor, limit: PAGE_SIZE }, signal),
    placeholderData: keepPreviousData,
  });
  return (
    <QueryState query={query} lines={3}>
      {(page) =>
        page.items.length === 0 ? (
          <p className="muted">{t('finance.bank.noConnection')}</p>
        ) : (
          <>
            <ul className="list-plain">
              {page.items.map((c) => (
                <ConnectionItem key={c.id} connection={c} manage={manage} />
              ))}
            </ul>
            <Pagination {...pager.props(page.next_cursor)} />
          </>
        )
      }
    </QueryState>
  );
}

function ConnectionItem({ connection: c, manage }: { connection: Connection; manage: boolean }) {
  const { t, i18n } = useTranslation();
  const client = useQueryClient();
  const lang = i18n.language;
  const sync = useMutation({
    mutationFn: () => syncConnection(c.id),
    onSuccess: () => client.invalidateQueries({ queryKey: bankKeys.all }),
  });
  const remove = useMutation({
    mutationFn: () => deleteConnection(c.id),
    onSuccess: () => client.invalidateQueries({ queryKey: bankKeys.all }),
  });
  const consent = consentState(c);
  return (
    <li>
      <div>
        <p>
          <strong>{c.name}</strong> —{' '}
          {t(`finance.bank.providers.${c.provider}` as 'finance.bank.providers.mock', {
            defaultValue: c.provider,
          })}
          {c.institution && ` (${c.institution.name}, ${c.institution.country})`}{' '}
          <StatusBadge kind="connection" status={c.status} />{' '}
          <span className="muted">{c.site_id}</span>
        </p>
        {consent === 'expiring' && c.expires_at && (
          <p className="warning">
            {t('finance.bank.consentExpiring', { date: formatDateTime(c.expires_at, lang) })}
          </p>
        )}
        {consent === 'expired' && <p className="warning">{t('finance.bank.consentExpired')}</p>}
        {c.status === 'error' && <p className="warning">{t('finance.bank.connectionError')}</p>}
        <p className="muted hint">
          {c.last_sync_at
            ? t('finance.bank.lastSync', { date: formatDateTime(c.last_sync_at, lang) })
            : t('finance.bank.neverSynced')}
          {c.last_sync_error && ` · ${t(`finance.bank.syncErrors.${c.last_sync_error}`)}`}
        </p>
        {sync.isSuccess && (
          <p role="status" className="success">
            {t('finance.bank.synced', { accounts: sync.data.accounts, count: sync.data.imported })}
          </p>
        )}
        {sync.isError && <ProblemAlert error={sync.error} />}
        {remove.isError && <ProblemAlert error={remove.error} />}
      </div>
      {manage && (
        <span className="actions">
          {c.status === 'pending' && c.auth_url && (
            <a className="button button-small" href={c.auth_url}>
              {t('finance.bank.resumeConsent')}
            </a>
          )}
          {c.status === 'active' && (
            <button
              type="button"
              className="button button-small"
              disabled={sync.isPending}
              onClick={() => sync.mutate()}
            >
              {sync.isPending ? t('finance.bank.syncing') : t('finance.bank.sync')}
            </button>
          )}
          <ConfirmAction
            danger
            label={t('finance.bank.disconnect')}
            message={t('finance.bank.disconnectConfirm', { name: c.name })}
            onConfirm={() => remove.mutateAsync()}
          />
        </span>
      )}
    </li>
  );
}
