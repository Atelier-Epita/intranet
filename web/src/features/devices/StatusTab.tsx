import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Edit01, Key01, Trash01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { deleteDevice, rotateCredentials } from '../../api/devices';
import type { Device } from '../../api/deviceTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { useConfirm } from '../../components/overlay/ConfirmDialog';
import { toast } from '../../components/toast';
import { formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { useSites } from '../members/queries';
import { InfoRow, KindLabel, SectionTitle } from './common';
import { useDeviceModal } from './overlays';
import { PrinterCard } from './PrinterCard';
import { deviceKeys } from './queries';
import { Credentials } from './RegisterModal';

/** Device overview: identity, metadata, printer state, API key and administration. */
export function StatusTab({ device, onDeleted }: { device: Device; onDeleted: () => void }) {
  const { t, i18n } = useTranslation();
  const sites = useSites();
  const site = sites.data?.find((s) => s.id === device.site_id)?.name ?? device.site_id;
  const metadata = Object.entries(device.metadata ?? {});
  return (
    <div className="flex flex-col gap-6">
      <dl className="divide-y divide-secondary">
        <InfoRow label={t('devices.fields.kind')}>
          <KindLabel kind={device.kind} />
        </InfoRow>
        <InfoRow label={t('devices.fields.site')}>{site}</InfoRow>
        {device.model && <InfoRow label={t('devices.fields.model')}>{device.model}</InfoRow>}
        <InfoRow label={t('devices.fields.lastSeen')}>
          {device.last_seen_at
            ? formatDateTime(device.last_seen_at, i18n.language)
            : t('devices.neverSeen')}
        </InfoRow>
        {metadata.map(([k, v]) => (
          <InfoRow key={k} label={<code>{k}</code>}>
            {v}
          </InfoRow>
        ))}
      </dl>
      {device.kind === 'printer_3d' && <PrinterCard device={device} />}
      <Admin device={device} onDeleted={onDeleted} />
    </div>
  );
}

function Admin({ device, onDeleted }: { device: Device; onDeleted: () => void }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const confirm = useConfirm();
  const client = useQueryClient();
  const edit = useDeviceModal('device-edit');
  const rotate = useMutation({
    mutationFn: () => rotateCredentials(device.id),
    onSuccess: (creds) => client.setQueryData(deviceKeys.detail(device.id), creds.device),
  });
  const remove = useMutation({
    mutationFn: () => deleteDevice(device.id),
    onSuccess: () => {
      toast.success(t('devices.settings.deleted', { name: device.name }));
      void client.invalidateQueries({ queryKey: deviceKeys.lists() });
      onDeleted();
    },
  });
  const update = can(Permissions.devicesUpdate);
  const del = can(Permissions.devicesDelete);

  return (
    <section aria-labelledby="credentials-title" className="flex flex-col gap-3">
      <SectionTitle id="credentials-title" title={t('devices.credentials.title')} />
      <p className="text-sm text-tertiary">
        {device.key_prefix
          ? t('devices.credentials.prefix', { prefix: device.key_prefix })
          : t('devices.credentials.none')}
      </p>
      {(update || del) && (
        <div className="flex flex-wrap gap-2">
          {update && (
            <Button color="secondary" size="sm" iconLeading={Edit01} onPress={() => edit.open()}>
              {t('common.edit')}
            </Button>
          )}
          {update && (
            <Button
              color="secondary"
              size="sm"
              iconLeading={Key01}
              isLoading={rotate.isPending}
              onPress={async () => {
                const ok = await confirm({
                  title: t('devices.credentials.rotate'),
                  description: t('devices.credentials.rotateConfirm'),
                  confirmLabel: t('devices.credentials.rotate'),
                  destructive: true,
                });
                if (ok) rotate.mutate();
              }}
            >
              {t('devices.credentials.rotate')}
            </Button>
          )}
          {del && (
            <Button
              color="secondary-destructive"
              size="sm"
              iconLeading={Trash01}
              isLoading={remove.isPending}
              onPress={async () => {
                const ok = await confirm({
                  title: t('devices.settings.deleteTitle'),
                  description: t('devices.settings.deleteConfirm', { name: device.name }),
                  confirmLabel: t('common.delete'),
                  destructive: true,
                });
                if (ok) remove.mutate();
              }}
            >
              {t('common.delete')}
            </Button>
          )}
        </div>
      )}
      {rotate.isError && <ProblemAlert error={rotate.error} />}
      {remove.isError && <ProblemAlert error={remove.error} />}
      {rotate.data && <Credentials creds={rotate.data} onClose={() => rotate.reset()} />}
    </section>
  );
}
