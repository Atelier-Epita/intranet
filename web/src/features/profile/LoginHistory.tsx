import { useTranslation } from 'react-i18next';
import { listMyLogins } from '../../api/authz';
import type { Login } from '../../api/authzTypes';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { StatusBadge } from '../../components/StatusBadge';
import { formatDateTime } from '../../lib/dates';
import { usePagedList } from '../../lib/usePagedList';
import { authzKeys } from '../authz/queries';

/** The caller's login history, newest first. */
export function LoginHistory() {
  const { t, i18n } = useTranslation();
  const list = usePagedList(authzKeys.myLogins, {}, listMyLogins, { limit: 20 });
  const columns: Column<Login>[] = [
    {
      id: 'time',
      header: t('profile.logins.time'),
      isRowHeader: true,
      cell: (l) => formatDateTime(l.time, i18n.language),
    },
    {
      id: 'outcome',
      header: t('profile.logins.outcome'),
      cell: (l) => (
        <StatusBadge tone={l.outcome === 'success' ? 'success' : 'error'}>
          {t(`profile.logins.outcomes.${l.outcome}`)}
        </StatusBadge>
      ),
    },
    { id: 'ip', header: t('profile.logins.ip'), hideBelow: 'sm', cell: (l) => l.ip || '—' },
    {
      id: 'device',
      header: t('profile.logins.device'),
      hideBelow: 'md',
      cell: (l) => (
        <span className="line-clamp-2 max-w-[max(24rem,40cqi)] break-all">
          {l.user_agent || '—'}
        </span>
      ),
    },
  ];
  return (
    <DataTable
      label={t('profile.logins.title')}
      columns={columns}
      {...list}
      getRowId={(l) => l.id}
      empty={<EmptyState compact title={t('profile.logins.empty')} />}
    />
  );
}
