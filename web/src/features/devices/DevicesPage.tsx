import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listDevices } from '../../api/devices';
import {
  DEVICE_KINDS,
  DEVICE_STATUSES,
  type DeviceKind,
  type DeviceStatus,
} from '../../api/deviceTypes';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { Pagination } from '../../components/Pagination';
import { formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { useSites } from '../members/queries';
import { KindLabel, StatusBadge } from './common';
import { FilterSelect } from './FilterSelect';
import { deviceKeys, PAGE_SIZE } from './queries';

/** Registered devices of the readable sites, filtered by site, kind and status. */
export function DevicesPage() {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const sites = useSites();
  const [site, setSite] = useState('');
  const [kind, setKind] = useState<DeviceKind | ''>('');
  const [status, setStatus] = useState<DeviceStatus | ''>('');
  const pager = useCursorPagination(`${site}|${kind}|${status}`);
  const query = useQuery({
    queryKey: [...deviceKeys.lists(), site, kind, status, pager.cursor],
    queryFn: ({ signal }) =>
      listDevices({ site, kind, status, cursor: pager.cursor, limit: PAGE_SIZE }, signal),
    placeholderData: keepPreviousData,
  });
  const siteName = (id: string) => sites.data?.find((s) => s.id === id)?.name ?? id;
  return (
    <section aria-labelledby="devices-title">
      <div className="page-header">
        <h2 id="devices-title">{t('devices.sections.list')}</h2>
        <span className="actions">
          <Link to="/app/devices/labels" className="button">
            {t('devices.labels.title')}
          </Link>
          {can(Permissions.devicesCreate) && (
            <Link to="/app/devices/new" className="button button-primary">
              {t('devices.register.action')}
            </Link>
          )}
        </span>
      </div>
      <div className="toolbar">
        <FilterSelect
          label={t('devices.fields.site')}
          value={site}
          onChange={setSite}
          options={(sites.data ?? []).map((s) => ({ value: s.id, label: s.name }))}
        />
        <FilterSelect
          label={t('devices.fields.kind')}
          value={kind}
          onChange={(v) => setKind(v as DeviceKind | '')}
          options={DEVICE_KINDS.map((k) => ({ value: k, label: t(`devices.kinds.${k}`) }))}
        />
        <FilterSelect
          label={t('devices.fields.status')}
          value={status}
          onChange={(v) => setStatus(v as DeviceStatus | '')}
          options={DEVICE_STATUSES.map((s) => ({
            value: s,
            label: t(`devices.statuses.device.${s}`),
          }))}
        />
      </div>
      <QueryState query={query} lines={6}>
        {(page) =>
          page.items.length === 0 ? (
            <p className="muted">{t('devices.empty')}</p>
          ) : (
            <>
              <ul className="list-plain">
                {page.items.map((d) => (
                  <li key={d.id}>
                    <span>
                      <Link to="/app/devices/$deviceId" params={{ deviceId: d.id }}>
                        {d.name}
                      </Link>{' '}
                      <span className="muted">
                        <KindLabel kind={d.kind} /> · {siteName(d.site_id)}
                        {d.model && ` · ${d.model}`}
                      </span>
                    </span>
                    <span>
                      <StatusBadge kind="device" status={d.status} />{' '}
                      <span className="muted hint">
                        {d.last_seen_at
                          ? t('devices.lastSeen', {
                              date: formatDateTime(d.last_seen_at, i18n.language),
                            })
                          : t('devices.neverSeen')}
                      </span>
                    </span>
                  </li>
                ))}
              </ul>
              <Pagination {...pager.props(page.next_cursor)} />
            </>
          )
        }
      </QueryState>
    </section>
  );
}
