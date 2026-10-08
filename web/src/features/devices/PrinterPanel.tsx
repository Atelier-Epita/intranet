import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { syncMoonraker } from '../../api/devices';
import type { Device } from '../../api/deviceTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { MoonrakerForm } from './MoonrakerForm';
import { PrintsList } from './PrintsList';
import { deviceKeys } from './queries';

function temp(value: number | undefined, target: number | undefined): string {
  if (value === undefined) return '—';
  const v = `${value.toFixed(1)} °C`;
  return target ? `${v} / ${target.toFixed(0)} °C` : v;
}

/** 3D printer: Klipper state, Moonraker settings, manual sync and prints. */
export function PrinterPanel({ device }: { device: Device }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const sync = useMutation({
    mutationFn: () => syncMoonraker(device.id),
    onSuccess: () => client.invalidateQueries({ queryKey: deviceKeys.all }),
  });
  const p = device.printer;
  const m = device.moonraker;
  const update = can(Permissions.devicesUpdate);
  return (
    <>
      <section aria-labelledby="printer-title">
        <h3 id="printer-title">{t('devices.printer.title')}</h3>
        {p ? (
          <dl className="dl">
            <dt>{t('devices.printer.state')}</dt>
            <dd>
              {t(
                `devices.printer.states.${p.state ?? 'unknown'}` as 'devices.printer.states.unknown',
                { defaultValue: p.state },
              )}
            </dd>
            {p.filename && (
              <>
                <dt>{t('devices.printer.file')}</dt>
                <dd>{p.filename}</dd>
              </>
            )}
            {p.progress !== undefined && (
              <>
                <dt>{t('devices.printer.progress')}</dt>
                <dd>
                  <progress max={1} value={p.progress} /> {Math.round(p.progress * 100)} %
                </dd>
              </>
            )}
            <dt>{t('devices.printer.extruder')}</dt>
            <dd>{temp(p.extruder_temp, p.extruder_target)}</dd>
            <dt>{t('devices.printer.bed')}</dt>
            <dd>{temp(p.bed_temp, p.bed_target)}</dd>
          </dl>
        ) : (
          <p className="muted">{t('devices.printer.noState')}</p>
        )}
        <p className="muted hint">
          {m?.last_sync_at
            ? t('devices.printer.lastSync', { date: formatDateTime(m.last_sync_at, i18n.language) })
            : t('devices.printer.neverSynced')}
          {m?.last_error &&
            ` · ${t(`devices.printer.errors.${m.last_error}` as 'devices.printer.errors.unreachable', { defaultValue: m.last_error })}`}
        </p>
        {sync.isSuccess && (
          <p role="status" className="success">
            {t('devices.printer.synced', { count: sync.data.prints })}
          </p>
        )}
        {sync.isError && <ProblemAlert error={sync.error} />}
        {update && m?.url && (
          <button
            type="button"
            className="button"
            disabled={sync.isPending}
            onClick={() => sync.mutate()}
          >
            {t('devices.printer.sync')}
          </button>
        )}
      </section>
      {update && <MoonrakerForm device={device} />}
      <PrintsList device={device} />
    </>
  );
}
