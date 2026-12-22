import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { RefreshCw01, Settings01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { syncMoonraker } from '../../api/devices';
import type { Device } from '../../api/deviceTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { Card } from '../../components/Card';
import { DetailRow } from '../../components/DetailRow';
import { toast } from '../../components/toast';
import { formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { useDeviceModal } from './overlays';
import { deviceKeys } from './queries';

function temp(value: number | undefined, target: number | undefined): string {
  if (value === undefined) return '—';
  const v = `${value.toFixed(1)} °C`;
  return target ? `${v} / ${target.toFixed(0)} °C` : v;
}

/** 3D printer: Klipper state, manual sync and access to the Moonraker settings. */
export function PrinterCard({ device }: { device: Device }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const moonraker = useDeviceModal('device-moonraker');
  const sync = useMutation({
    mutationFn: () => syncMoonraker(device.id),
    onSuccess: (r) => {
      toast.success(t('devices.printer.synced', { count: r.prints }));
      void client.invalidateQueries({ queryKey: deviceKeys.all });
    },
  });
  const p = device.printer;
  const m = device.moonraker;
  const update = can(Permissions.devicesUpdate);
  const progress = p?.progress === undefined ? undefined : Math.round(p.progress * 100);
  return (
    <Card
      title={t('devices.printer.title')}
      titleAs="h3"
      description={
        <>
          {m?.last_sync_at
            ? t('devices.printer.lastSync', { date: formatDateTime(m.last_sync_at, i18n.language) })
            : t('devices.printer.neverSynced')}
          {m?.last_error && (
            <span className="text-error-primary">
              {' · '}
              {t(`devices.printer.errors.${m.last_error}` as 'devices.printer.errors.unreachable', {
                defaultValue: m.last_error,
              })}
            </span>
          )}
        </>
      }
      footer={
        update && (
          <div className="flex flex-wrap gap-2">
            {m?.url && (
              <Button
                color="secondary"
                size="sm"
                iconLeading={RefreshCw01}
                isLoading={sync.isPending}
                onPress={() => sync.mutate()}
              >
                {t('devices.printer.sync')}
              </Button>
            )}
            <Button
              color="secondary"
              size="sm"
              iconLeading={Settings01}
              onPress={() => moonraker.open()}
            >
              {t('devices.moonraker.open')}
            </Button>
          </div>
        )
      }
    >
      {p ? (
        <dl className="divide-y divide-secondary">
          <DetailRow label={t('devices.printer.state')}>
            {t(
              `devices.printer.states.${p.state ?? 'unknown'}` as 'devices.printer.states.unknown',
              {
                defaultValue: p.state,
              },
            )}
          </DetailRow>
          {p.filename && <DetailRow label={t('devices.printer.file')}>{p.filename}</DetailRow>}
          {progress !== undefined && (
            <DetailRow label={t('devices.printer.progress')}>
              <span className="flex items-center gap-3">
                <progress
                  max={100}
                  value={progress}
                  className="h-2 w-full max-w-48 overflow-hidden rounded-full accent-brand-500"
                  aria-label={t('devices.printer.progress')}
                />
                <span className="tabular-nums">{progress} %</span>
              </span>
            </DetailRow>
          )}
          <DetailRow label={t('devices.printer.extruder')}>
            {temp(p.extruder_temp, p.extruder_target)}
          </DetailRow>
          <DetailRow label={t('devices.printer.bed')}>{temp(p.bed_temp, p.bed_target)}</DetailRow>
        </dl>
      ) : (
        <p className="text-sm text-tertiary">{t('devices.printer.noState')}</p>
      )}
      {sync.isError && <ProblemAlert error={sync.error} />}
    </Card>
  );
}
