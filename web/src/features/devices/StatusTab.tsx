import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Edit01, Key01, Trash01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { deleteDevice, rotateCredentials } from '../../api/devices';
import type { Device } from '../../api/deviceTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { ActionBar } from '../../components/ActionBar';
import { Columns } from '../../components/Columns';
import { DetailRow } from '../../components/DetailRow';
import { useConfirmDelete } from '../../components/overlay/ConfirmDialog';
import { SectionHeader } from '../../components/SectionHeader';
import { toast } from '../../components/toast';
import { formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { useSiteName } from '../common/SiteField';
import { KindLabel } from './common';
import { useDeviceModal } from './overlays';
import { PrinterCard } from './PrinterCard';
import { deviceKeys } from './queries';
import { Credentials } from './RegisterModal';

/** Device overview: identity, metadata, printer state, API key and administration. */
export function StatusTab({ device, onDeleted }: { device: Device; onDeleted: () => void }) {
  const { t, i18n } = useTranslation();
  const siteName = useSiteName();
  const metadata = Object.entries(device.metadata ?? {});
  return (
    <Columns side={<Admin device={device} onDeleted={onDeleted} />}>
      <dl className="divide-y divide-secondary">
        <DetailRow label={t('devices.fields.kind')}>
          <KindLabel kind={device.kind} />
        </DetailRow>
        <DetailRow label={t('devices.fields.site')}>{siteName(device.site_id)}</DetailRow>
        {device.model && <DetailRow label={t('devices.fields.model')}>{device.model}</DetailRow>}
        <DetailRow label={t('devices.fields.lastSeen')}>
          {device.last_seen_at
            ? formatDateTime(device.last_seen_at, i18n.language)
            : t('devices.neverSeen')}
        </DetailRow>
        {metadata.map(([k, v]) => (
          <DetailRow key={k} label={<code>{k}</code>}>
            {v}
          </DetailRow>
        ))}
      </dl>
      {device.kind === 'printer_3d' && <PrinterCard device={device} />}
    </Columns>
  );
}

function Admin({ device, onDeleted }: { device: Device; onDeleted: () => void }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const confirm = useConfirmDelete();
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
      <SectionHeader titleId="credentials-title" title={t('devices.credentials.title')} />
      <p className="text-sm text-tertiary">
        {device.key_prefix
          ? t('devices.credentials.prefix', { prefix: device.key_prefix })
          : t('devices.credentials.none')}
      </p>
      {(update || del) && (
        <ActionBar>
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
                const ok = await confirm(
                  t('devices.credentials.rotate'),
                  t('devices.credentials.rotateConfirm'),
                  t('devices.credentials.rotate'),
                );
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
                const ok = await confirm(
                  t('devices.settings.deleteTitle'),
                  t('devices.settings.deleteConfirm', { name: device.name }),
                );
                if (ok) remove.mutate();
              }}
            >
              {t('common.delete')}
            </Button>
          )}
        </ActionBar>
      )}
      {rotate.isError && <ProblemAlert error={rotate.error} />}
      {remove.isError && <ProblemAlert error={remove.error} />}
      {rotate.data && <Credentials creds={rotate.data} onClose={() => rotate.reset()} />}
    </section>
  );
}
