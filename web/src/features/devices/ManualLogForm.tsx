import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { type FormEvent, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { deviceArn, logJob } from '../../api/devices';
import type { Device, LogInput } from '../../api/deviceTypes';
import { listFiles } from '../../api/files';
import { ProblemAlert } from '../../app/ProblemAlert';
import { StockItemPicker } from '../finance/StockItemPicker';
import { ProjectPicker } from '../projects/ProjectPicker';
import { deviceKeys } from './queries';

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

/** Manual job log of a cutter or embroidery machine, with the consumables used. */
export function ManualLogForm({ device }: { device: Device }) {
  const { t } = useTranslation();
  const id = useId();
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
      setNotes('');
      setFileId('');
      setRows([{ itemId: '', quantity: '' }]);
      void client.invalidateQueries({ queryKey: deviceKeys.jobs() });
    },
  });
  const setRow = (i: number, patch: Partial<ConsumableRow>) =>
    setRows((cur) => cur.map((r, j) => (j === i ? { ...r, ...patch } : r)));

  function submit(e: FormEvent) {
    e.preventDefault();
    const { input, errors: found } = logInput({ projectId, fileId, notes, rows });
    setErrors(found);
    if (input) save.mutate(input);
  }

  return (
    <form onSubmit={submit} noValidate aria-labelledby={`${id}-title`}>
      <h3 id={`${id}-title`}>{t('devices.log.title')}</h3>
      <div className="field">
        <label htmlFor={`${id}-project`}>{t('devices.fields.project')}</label>
        <ProjectPicker
          id={`${id}-project`}
          value={projectId}
          site={device.site_id}
          onChange={(p) => setProjectId(p)}
        />
      </div>
      <div className="field">
        <label htmlFor={`${id}-file`}>{t('devices.log.file')}</label>
        <select
          id={`${id}-file`}
          className="input"
          value={fileId}
          onChange={(e) => setFileId(e.target.value)}
        >
          <option value="">—</option>
          {files.data?.items.map((f) => (
            <option key={f.id} value={f.id}>
              {f.name}
            </option>
          ))}
        </select>
      </div>
      <div className="field">
        <label htmlFor={`${id}-notes`}>{t('devices.log.notes')}</label>
        <textarea
          id={`${id}-notes`}
          className="input"
          maxLength={1000}
          value={notes}
          onChange={(e) => setNotes(e.target.value)}
        />
        {errors.notes && <span className="field-error">{t('validation.max')}</span>}
      </div>
      <fieldset className="field">
        <legend>{t('devices.log.consumables')}</legend>
        {rows.map((r, i) => (
          // biome-ignore lint/suspicious/noArrayIndexKey: rows have no identity of their own.
          <div key={i} className="actions">
            <StockItemPicker
              value={r.itemId}
              site={device.site_id}
              line={i + 1}
              onChange={(itemId) => setRow(i, { itemId })}
            />
            <label htmlFor={`${id}-q${i}`} className="visually-hidden">
              {t('devices.log.quantity', { n: i + 1 })}
            </label>
            <input
              id={`${id}-q${i}`}
              className="input"
              inputMode="decimal"
              placeholder={t('devices.log.quantityPlaceholder')}
              value={r.quantity}
              onChange={(e) => setRow(i, { quantity: e.target.value })}
            />
          </div>
        ))}
        {rows.length < 20 && (
          <button
            type="button"
            className="button button-small"
            onClick={() => setRows((cur) => [...cur, { itemId: '', quantity: '' }])}
          >
            {t('devices.log.addConsumable')}
          </button>
        )}
        {errors.consumables && (
          <span className="field-error">{t('devices.log.consumablesInvalid')}</span>
        )}
      </fieldset>
      {save.isSuccess && (
        <p role="status" className="success">
          {t('devices.log.saved')}
        </p>
      )}
      {save.isError && <ProblemAlert error={save.error} />}
      <button type="submit" className="button button-primary" disabled={save.isPending}>
        {t('devices.log.submit')}
      </button>
    </form>
  );
}
