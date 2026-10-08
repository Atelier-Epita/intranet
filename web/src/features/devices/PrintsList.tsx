import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { consumePrint, listPrints } from '../../api/devices';
import { type Device, PRINT_STATUSES, type Print, type PrintStatus } from '../../api/deviceTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { Pagination } from '../../components/Pagination';
import { formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { MemberName } from '../projects/MemberName';
import { AttributionForm } from './AttributionForm';
import { StatusBadge, StockState } from './common';
import { FilterSelect } from './FilterSelect';
import { deviceKeys, PAGE_SIZE } from './queries';

/** Prints of a 3D printer, newest first, with their attribution. */
export function PrintsList({ device }: { device: Device }) {
  const { t } = useTranslation();
  const [status, setStatus] = useState<PrintStatus | ''>('');
  const [unattributed, setUnattributed] = useState(false);
  const pager = useCursorPagination(`${status}|${unattributed}`);
  const query = useQuery({
    queryKey: [...deviceKeys.prints(device.id), status, unattributed, pager.cursor],
    queryFn: ({ signal }) =>
      listPrints(
        device.id,
        { status, unattributed, cursor: pager.cursor, limit: PAGE_SIZE },
        signal,
      ),
    placeholderData: keepPreviousData,
  });
  return (
    <section aria-labelledby="prints-title">
      <h3 id="prints-title">{t('devices.prints.title')}</h3>
      <div className="toolbar">
        <FilterSelect
          label={t('devices.fields.status')}
          value={status}
          onChange={(v) => setStatus(v as PrintStatus | '')}
          options={PRINT_STATUSES.map((s) => ({
            value: s,
            label: t(`devices.statuses.print.${s}`),
          }))}
        />
        <label className="choice">
          <input
            type="checkbox"
            checked={unattributed}
            onChange={(e) => setUnattributed(e.target.checked)}
          />{' '}
          {t('devices.prints.unattributed')}
        </label>
      </div>
      <QueryState query={query} lines={4}>
        {(page) =>
          page.items.length === 0 ? (
            <p className="muted">{t('devices.prints.empty')}</p>
          ) : (
            <>
              <ul className="list-plain">
                {page.items.map((p) => (
                  <PrintItem key={p.id} device={device} print={p} />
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

function PrintItem({ device, print: p }: { device: Device; print: Print }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const [editing, setEditing] = useState(false);
  const consume = useMutation({
    mutationFn: () => consumePrint(p.id),
    onSuccess: () => client.invalidateQueries({ queryKey: deviceKeys.prints(device.id) }),
  });
  const submit = can(Permissions.jobSubmit);
  return (
    <li>
      <div>
        <p>
          <strong>{p.filename}</strong> <StatusBadge kind="print" status={p.status} />
        </p>
        <p className="muted hint">
          {p.started_at && formatDateTime(p.started_at, i18n.language)}
          {p.filament_used_mm !== undefined &&
            ` · ${t('devices.prints.filament', { m: (p.filament_used_mm / 1000).toFixed(2) })}`}
        </p>
        <p>
          {p.user_id || p.project_id ? (
            <>
              {p.user_id && <MemberName id={p.user_id} />}
              {p.project_id && (
                <>
                  {' · '}
                  <Link to="/app/projects/$projectId" params={{ projectId: p.project_id }}>
                    {t('devices.prints.project')}
                  </Link>
                </>
              )}
            </>
          ) : (
            <span className="muted">{t('devices.prints.notAttributed')}</span>
          )}
        </p>
        {p.stock && (
          <p className="hint">
            <StockState line={p.stock} />
          </p>
        )}
        {consume.isError && <ProblemAlert error={consume.error} />}
        {editing && <AttributionForm device={device} print={p} onDone={() => setEditing(false)} />}
      </div>
      {submit && !editing && (
        <span className="actions">
          <button type="button" className="button button-small" onClick={() => setEditing(true)}>
            {t('devices.prints.attribute')}
          </button>
          {p.stock?.status === 'failed' && (
            <button
              type="button"
              className="button button-small"
              disabled={consume.isPending}
              onClick={() => consume.mutate()}
            >
              {t('devices.stock.retry')}
            </button>
          )}
        </span>
      )}
    </li>
  );
}
