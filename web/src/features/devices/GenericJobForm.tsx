import { useMutation, useQueryClient } from '@tanstack/react-query';
import { type FormEvent, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { submitJob } from '../../api/devices';
import type { Device, JobInput } from '../../api/deviceTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { Field } from '../../components/Field';
import { ProjectPicker } from '../projects/ProjectPicker';
import { deviceKeys, parsePayload } from './queries';

/** Generic job for a Raspberry Pi (free-form JSON payload). */
export function GenericJobForm({ device }: { device: Device }) {
  const { t } = useTranslation();
  const id = useId();
  const client = useQueryClient();
  const [raw, setRaw] = useState('{\n  "action": "ping"\n}');
  const [projectId, setProjectId] = useState('');
  const [error, setError] = useState<string>();
  const send = useMutation({
    mutationFn: (input: JobInput) => submitJob(device.id, input),
    onSuccess: () => client.invalidateQueries({ queryKey: deviceKeys.jobs() }),
  });

  function submit(e: FormEvent) {
    e.preventDefault();
    const { payload, error: found } = parsePayload(raw);
    setError(found);
    if (payload) send.mutate({ payload, project_id: projectId || undefined });
  }

  return (
    <form onSubmit={submit} noValidate aria-labelledby={`${id}-title`}>
      <h3 id={`${id}-title`}>{t('devices.generic.title')}</h3>
      <Field
        name="payload"
        label={t('devices.generic.payload')}
        error={error}
        hint={t('devices.generic.hint')}
      >
        {(a) => (
          <textarea
            {...a}
            className="input"
            rows={6}
            spellCheck={false}
            value={raw}
            onChange={(e) => setRaw(e.target.value)}
          />
        )}
      </Field>
      <div className="field">
        <label htmlFor={`${id}-project`}>{t('devices.fields.project')}</label>
        <ProjectPicker
          id={`${id}-project`}
          value={projectId}
          site={device.site_id}
          onChange={(p) => setProjectId(p)}
        />
      </div>
      {send.isSuccess && (
        <p role="status" className="success">
          {t('devices.generic.queued')}
        </p>
      )}
      {send.isError && <ProblemAlert error={send.error} />}
      <button type="submit" className="button button-primary" disabled={send.isPending}>
        {t('devices.generic.submit')}
      </button>
    </form>
  );
}
