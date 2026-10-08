import { useMutation, useQueryClient } from '@tanstack/react-query';
import { type FormEvent, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { attributePrint } from '../../api/devices';
import type { Device, Print } from '../../api/deviceTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { ProjectPicker } from '../projects/ProjectPicker';
import { MemberSelect } from './MemberSelect';
import { deviceKeys } from './queries';

export interface AttributionFormProps {
  device: Device;
  print: Print;
  onDone: () => void;
}

/** Manual attribution of a print to a member and/or a project, with optional filament use. */
export function AttributionForm({ device, print, onDone }: AttributionFormProps) {
  const { t } = useTranslation();
  const { me } = useSession();
  const id = useId();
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
      await client.invalidateQueries({ queryKey: deviceKeys.prints(device.id) });
      onDone();
    },
  });

  function submit(e: FormEvent) {
    e.preventDefault();
    save.mutate();
  }

  return (
    <form
      onSubmit={submit}
      noValidate
      aria-label={t('devices.prints.attributeTitle', { file: print.filename })}
    >
      <MemberSelect value={userId} onChange={setUserId} />
      <div className="field">
        <label htmlFor={`${id}-project`}>{t('devices.fields.project')}</label>
        <ProjectPicker
          id={`${id}-project`}
          value={projectId}
          site={device.site_id}
          onChange={(p) => setProjectId(p)}
        />
      </div>
      {mapped && !consumed && (
        <label className="choice">
          <input type="checkbox" checked={consume} onChange={(e) => setConsume(e.target.checked)} />{' '}
          {t('devices.prints.consume', { mm: Math.round(print.filament_used_mm ?? 0) })}
        </label>
      )}
      {save.isError && <ProblemAlert error={save.error} />}
      <span className="actions">
        <button type="submit" className="button button-primary" disabled={save.isPending}>
          {t('devices.prints.attribute')}
        </button>
        <button type="button" className="button" onClick={onDone}>
          {t('confirm.cancel')}
        </button>
      </span>
    </form>
  );
}
