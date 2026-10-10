import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { attributePrint, getPrint } from '../../api/devices';
import type { Device, Print } from '../../api/deviceTypes';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { FormModal } from '../../components/form/FormModal';
import { CheckboxField } from '../../components/form/fields';
import { AppModal } from '../../components/overlay/AppModal';
import { toast } from '../../components/toast';
import { ProjectPicker } from '../projects/ProjectPicker';
import { MemberPicker } from './pickers';
import { deviceKeys } from './queries';

export interface AttributionModalProps {
  device: Device;
  printId: string;
  /** The print when already loaded by the list. */
  initial?: Print;
  onClose: () => void;
}

/** Manual attribution of a print to a member and/or a project, with optional filament use. */
export function AttributionModal({ device, printId, initial, onClose }: AttributionModalProps) {
  const { t } = useTranslation();
  const query = useQuery({
    queryKey: [...deviceKeys.prints(device.id), 'detail', printId],
    queryFn: ({ signal }) => getPrint(printId, signal),
    enabled: !initial,
  });
  const print = initial ?? query.data;
  if (print) return <AttributionForm device={device} print={print} onClose={onClose} />;
  return (
    <AppModal
      isOpen
      onOpenChange={(open) => !open && onClose()}
      title={t('devices.prints.attribute')}
    >
      <QueryState query={query}>{() => null}</QueryState>
    </AppModal>
  );
}

function AttributionForm({
  device,
  print,
  onClose,
}: Omit<AttributionModalProps, 'printId' | 'initial'> & { print: Print }) {
  const { t } = useTranslation();
  const { me } = useSession();
  const client = useQueryClient();
  const [userId, setUserId] = useState(print.user_id ?? me.id);
  const [projectId, setProjectId] = useState(print.project_id ?? '');
  const mapped = Boolean(device.moonraker?.filament_item_id);
  const consumed = print.stock?.status === 'done';
  const [consume, setConsume] = useState(mapped && !print.stock);
  const save = useMutation({
    mutationFn: () =>
      attributePrint(print.id, {
        user_id: userId,
        project_id: projectId,
        consume_filament: consume && !consumed,
      }),
    onSuccess: async () => {
      toast.success(t('devices.prints.attributed'));
      await client.invalidateQueries({ queryKey: deviceKeys.prints(device.id) });
      onClose();
    },
  });

  return (
    <FormModal
      isOpen
      onOpenChange={(open) => !open && onClose()}
      title={t('devices.prints.attributeTitle', { file: print.filename })}
      onSubmit={() => save.mutate()}
      isSubmitting={save.isPending}
      error={save.error}
      submitLabel={t('devices.prints.attribute')}
    >
      <MemberPicker label={t('devices.prints.member')} value={userId} onChange={setUserId} />
      <ProjectPicker
        label={t('devices.fields.project')}
        value={projectId}
        site={device.site_id}
        onChange={(p) => setProjectId(p)}
      />
      {mapped && !consumed && (
        <CheckboxField
          label={t('devices.prints.consume', { mm: Math.round(print.filament_used_mm ?? 0) })}
          checked={consume}
          onChange={setConsume}
        />
      )}
    </FormModal>
  );
}
