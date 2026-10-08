import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useNavigate } from '@tanstack/react-router';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { deleteDevice, rotateCredentials, updateDevice } from '../../api/devices';
import type { Device } from '../../api/deviceTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { ConfirmAction } from '../../components/ConfirmAction';
import { Field } from '../../components/Field';
import { serverFieldErrors } from '../../lib/forms';
import { Permissions } from '../../lib/permissions';
import { AgentSetup } from './AgentSetup';
import { deviceKeys } from './queries';

/** Edition of a device (name, model, disabled), key rotation and deletion. */
export function DeviceSettings({ device }: { device: Device }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const navigate = useNavigate();
  const [name, setName] = useState(device.name);
  const [model, setModel] = useState(device.model ?? '');
  const [disabled, setDisabled] = useState(device.status === 'disabled');
  const [errors, setErrors] = useState<Record<string, string>>({});
  const refresh = () => client.invalidateQueries({ queryKey: deviceKeys.all });
  const save = useMutation({
    mutationFn: () =>
      updateDevice(device.id, {
        name: name.trim(),
        model: model.trim(),
        disabled,
        version: device.version,
      }),
    onSuccess: refresh,
    onError: (err) => setErrors(serverFieldErrors(err)),
  });
  const rotate = useMutation({
    mutationFn: () => rotateCredentials(device.id),
    onSuccess: refresh,
  });
  const remove = useMutation({
    mutationFn: () => deleteDevice(device.id),
    onSuccess: async () => {
      await refresh();
      void navigate({ to: '/app/devices' });
    },
  });
  const update = can(Permissions.devicesUpdate);

  function submit(e: FormEvent) {
    e.preventDefault();
    if (!name.trim()) {
      setErrors({ name: 'required' });
      return;
    }
    setErrors({});
    save.mutate();
  }

  return (
    <section aria-labelledby="settings-title">
      <h3 id="settings-title">{t('devices.settings.title')}</h3>
      {update && (
        <form onSubmit={submit} noValidate>
          <Field name="name" label={t('devices.fields.name')} required error={errors.name}>
            {(a) => (
              <input
                {...a}
                className="input"
                value={name}
                maxLength={100}
                onChange={(e) => setName(e.target.value)}
              />
            )}
          </Field>
          <Field name="model" label={t('devices.fields.model')} error={errors.model}>
            {(a) => (
              <input
                {...a}
                className="input"
                value={model}
                maxLength={100}
                onChange={(e) => setModel(e.target.value)}
              />
            )}
          </Field>
          <label className="choice">
            <input
              type="checkbox"
              checked={disabled}
              onChange={(e) => setDisabled(e.target.checked)}
            />{' '}
            {t('devices.settings.disabled')}
          </label>
          {save.isSuccess && (
            <p role="status" className="success">
              {t('devices.settings.saved')}
            </p>
          )}
          {save.isError && <ProblemAlert error={save.error} />}
          <button type="submit" className="button button-primary" disabled={save.isPending}>
            {t('common.save')}
          </button>
        </form>
      )}
      <h4>{t('devices.credentials.title')}</h4>
      <p className="muted hint">
        {device.key_prefix
          ? t('devices.credentials.prefix', { prefix: device.key_prefix })
          : t('devices.credentials.none')}
      </p>
      {rotate.data && <AgentSetup device={rotate.data.device} apiKey={rotate.data.api_key} />}
      {rotate.isError && <ProblemAlert error={rotate.error} />}
      {remove.isError && <ProblemAlert error={remove.error} />}
      <span className="actions">
        {update && (
          <ConfirmAction
            label={t('devices.credentials.rotate')}
            message={t('devices.credentials.rotateConfirm')}
            onConfirm={() => rotate.mutateAsync()}
          />
        )}
        {can(Permissions.devicesDelete) && (
          <ConfirmAction
            danger
            label={t('common.delete')}
            message={t('devices.settings.deleteConfirm', { name: device.name })}
            onConfirm={() => remove.mutateAsync()}
          />
        )}
      </span>
    </section>
  );
}
