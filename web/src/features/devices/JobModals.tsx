import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { deviceArn, logJob, submitJob } from '../../api/devices';
import type { Device, JobInput, LogInput } from '../../api/deviceTypes';
import { listFiles } from '../../api/files';
import { FormModal } from '../../components/form/FormModal';
import { SelectField, TextAreaField, TextInput } from '../../components/form/fields';
import { toast } from '../../components/toast';
import { ProjectPicker } from '../projects/ProjectPicker';
import { ItemPicker } from './pickers';
import { deviceKeys, parsePayload } from './queries';

export interface ConsumableRow {
  itemId: string;
  quantity: string;
}

/** Validates a manual log; consumables need an item and a positive quantity. */
export function logInput(v: {
  projectId: string;
  fileId: string;
  notes: string;
  rows: ConsumableRow[];
}): { input?: LogInput; errors: Record<string, string> } {
  const errors: Record<string, string> = {};
  if (v.notes.trim().length > 1000) errors.notes = 'max';
  const consumables = v.rows
    .filter((r) => r.itemId || r.quantity.trim())
    .map((r) => ({ item_id: r.itemId, quantity: Number(r.quantity.replace(',', '.')) }));
  if (consumables.some((c) => !c.item_id || !(c.quantity > 0))) errors.consumables = 'invalid';
  if (Object.keys(errors).length > 0) return { errors };
  return {
    errors,
    input: {
      project_id: v.projectId || undefined,
      file_id: v.fileId || undefined,
      notes: v.notes.trim() || undefined,
      consumables,
    },
  };
}

interface ModalProps {
  device: Device;
  onClose: () => void;
}

const NONE = '__none';

/** Manual job log of a cutter or embroidery machine, with the consumables used. */
export function ManualLogModal({ device, onClose }: ModalProps) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const [projectId, setProjectId] = useState('');
  const [fileId, setFileId] = useState('');
  const [notes, setNotes] = useState('');
  const [rows, setRows] = useState<ConsumableRow[]>([{ itemId: '', quantity: '' }]);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const owner = deviceArn(device);
  const files = useQuery({
    queryKey: ['files', 'owner', owner, 'log'],
    queryFn: ({ signal }) => listFiles(owner, { limit: 100 }, signal),
  });
  const save = useMutation({
    mutationFn: (input: LogInput) => logJob(device.id, input),
    onSuccess: () => {
      toast.success(t('devices.log.saved'));
      void client.invalidateQueries({ queryKey: deviceKeys.jobs() });
      onClose();
    },
  });
  const setRow = (i: number, patch: Partial<ConsumableRow>) =>
    setRows((cur) => cur.map((r, j) => (j === i ? { ...r, ...patch } : r)));

  function submit() {
    const { input, errors: found } = logInput({ projectId, fileId, notes, rows });
    setErrors(found);
    if (input) save.mutate(input);
  }

  return (
    <FormModal
      isOpen
      onOpenChange={(open) => !open && onClose()}
      title={t('devices.log.title')}
      size="lg"
      onSubmit={submit}
      isSubmitting={save.isPending}
      error={save.error}
      submitLabel={t('devices.log.submit')}
    >
      <ProjectPicker
        label={t('devices.fields.project')}
        value={projectId}
        site={device.site_id}
        onChange={(p) => setProjectId(p)}
      />
      <SelectField
        label={t('devices.log.file')}
        value={fileId || NONE}
        onChange={(f) => setFileId(f === NONE ? '' : f)}
        options={[
          { id: NONE, label: '—' },
          ...(files.data?.items ?? []).map((f) => ({ id: f.id, label: f.name })),
        ]}
      />
      <TextAreaField
        label={t('devices.log.notes')}
        maxLength={1000}
        value={notes}
        onChange={setNotes}
        error={errors.notes}
      />
      <fieldset className="flex min-w-0 flex-col gap-3">
        <legend className="mb-1.5 font-medium text-secondary text-sm">
          {t('devices.log.consumables')}
        </legend>
        {rows.map((r, i) => (
          <div
            // biome-ignore lint/suspicious/noArrayIndexKey: rows have no identity of their own.
            key={i}
            className="flex flex-col gap-2 sm:flex-row sm:items-end"
          >
            <ItemPicker
              label={t('devices.log.item', { n: i + 1 })}
              site={device.site_id}
              value={r.itemId}
              onChange={(itemId) => setRow(i, { itemId })}
            />
            <TextInput
              className="sm:w-32"
              label={t('devices.log.quantity', { n: i + 1 })}
              inputMode="decimal"
              value={r.quantity}
              onChange={(quantity) => setRow(i, { quantity })}
            />
          </div>
        ))}
        {rows.length < 20 && (
          <div>
            <Button
              color="secondary"
              size="sm"
              iconLeading={Plus}
              onPress={() => setRows((cur) => [...cur, { itemId: '', quantity: '' }])}
            >
              {t('devices.log.addConsumable')}
            </Button>
          </div>
        )}
        {errors.consumables && (
          <p role="alert" className="text-error-primary text-sm">
            {t('devices.log.consumablesInvalid')}
          </p>
        )}
      </fieldset>
    </FormModal>
  );
}

/** Generic job for a Raspberry Pi (free-form JSON payload). */
export function GenericJobModal({ device, onClose }: ModalProps) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const [raw, setRaw] = useState('{\n  "action": "ping"\n}');
  const [projectId, setProjectId] = useState('');
  const [error, setError] = useState<string>();
  const send = useMutation({
    mutationFn: (input: JobInput) => submitJob(device.id, input),
    onSuccess: () => {
      toast.success(t('devices.generic.queued'));
      void client.invalidateQueries({ queryKey: deviceKeys.jobs() });
      onClose();
    },
  });

  function submit() {
    const { payload, error: found } = parsePayload(raw);
    setError(found);
    if (payload) send.mutate({ payload, project_id: projectId || undefined });
  }

  return (
    <FormModal
      isOpen
      onOpenChange={(open) => !open && onClose()}
      title={t('devices.generic.title')}
      onSubmit={submit}
      isSubmitting={send.isPending}
      error={send.error}
      submitLabel={t('devices.generic.submit')}
    >
      <TextAreaField
        label={t('devices.generic.payload')}
        rows={6}
        value={raw}
        onChange={setRaw}
        hint={t('devices.generic.hint')}
        error={error}
        className="font-mono"
      />
      <ProjectPicker
        label={t('devices.fields.project')}
        value={projectId}
        site={device.site_id}
        onChange={(p) => setProjectId(p)}
      />
    </FormModal>
  );
}
