import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { registerDevice } from '../../api/devices';
import { DEVICE_KINDS, type DeviceInput, type DeviceKind } from '../../api/deviceTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { Field } from '../../components/Field';
import { serverFieldErrors } from '../../lib/forms';
import { LocationSelect } from '../inventory/LocationSelect';
import { useSites } from '../members/queries';
import { AgentSetup } from './AgentSetup';
import { FilterSelect } from './FilterSelect';
import { deviceKeys } from './queries';

export interface RegisterValues {
  kind: DeviceKind;
  name: string;
  site_id: string;
  location_id: string;
  model: string;
}

/** Validates a registration; returns the input or field errors. */
export function registerInput(v: RegisterValues): {
  input?: DeviceInput;
  errors: Record<string, string>;
} {
  const errors: Record<string, string> = {};
  const name = v.name.trim();
  if (!name) errors.name = 'required';
  else if (name.length > 100) errors.name = 'max';
  if (!v.site_id) errors.site_id = 'required';
  if (v.model.trim().length > 100) errors.model = 'max';
  if (Object.keys(errors).length > 0) return { errors };
  return {
    errors,
    input: {
      kind: v.kind,
      name,
      site_id: v.site_id,
      location_id: v.location_id || undefined,
      model: v.model.trim() || undefined,
    },
  };
}

/** Registers a device and shows its API key once, with the agent setup instructions. */
export function DeviceRegisterPage() {
  const { t } = useTranslation();
  const client = useQueryClient();
  const sites = useSites();
  const [v, setV] = useState<RegisterValues>({
    kind: 'label_printer',
    name: '',
    site_id: '',
    location_id: '',
    model: '',
  });
  const [errors, setErrors] = useState<Record<string, string>>({});
  const set = (patch: Partial<RegisterValues>) => setV((cur) => ({ ...cur, ...patch }));
  const register = useMutation({
    mutationFn: registerDevice,
    onSuccess: () => client.invalidateQueries({ queryKey: deviceKeys.all }),
    onError: (err) => setErrors(serverFieldErrors(err)),
  });

  function submit(e: FormEvent) {
    e.preventDefault();
    const { input, errors: found } = registerInput(v);
    setErrors(found);
    if (input) register.mutate(input);
  }

  if (register.data) {
    const { device, api_key } = register.data;
    return (
      <section>
        <p role="status" className="success">
          {t('devices.register.done')}
        </p>
        <AgentSetup device={device} apiKey={api_key} />
        <Link to="/app/devices/$deviceId" params={{ deviceId: device.id }} className="button">
          {t('devices.register.open')}
        </Link>
      </section>
    );
  }

  return (
    <form onSubmit={submit} noValidate aria-labelledby="register-title">
      <h2 id="register-title">{t('devices.register.title')}</h2>
      <FilterSelect
        label={t('devices.fields.kind')}
        value={v.kind}
        emptyLabel={null}
        onChange={(kind) => set({ kind: kind as DeviceKind })}
        options={DEVICE_KINDS.map((k) => ({ value: k, label: t(`devices.kinds.${k}`) }))}
      />
      <Field name="name" label={t('devices.fields.name')} required error={errors.name}>
        {(a) => (
          <input
            {...a}
            className="input"
            value={v.name}
            maxLength={100}
            onChange={(e) => set({ name: e.target.value })}
          />
        )}
      </Field>
      <Field name="site_id" label={t('devices.fields.site')} required error={errors.site_id}>
        {(a) => (
          <select
            {...a}
            className="input"
            value={v.site_id}
            onChange={(e) => set({ site_id: e.target.value, location_id: '' })}
          >
            <option value="">—</option>
            {sites.data?.map((s) => (
              <option key={s.id} value={s.id}>
                {s.name}
              </option>
            ))}
          </select>
        )}
      </Field>
      {v.site_id && (
        <LocationSelect
          key={v.site_id}
          site={v.site_id}
          value={v.location_id}
          onChange={(location_id) => set({ location_id })}
          label={t('devices.fields.location')}
        />
      )}
      <Field name="model" label={t('devices.fields.model')} error={errors.model}>
        {(a) => (
          <input
            {...a}
            className="input"
            value={v.model}
            maxLength={100}
            onChange={(e) => set({ model: e.target.value })}
          />
        )}
      </Field>
      {register.isError && <ProblemAlert error={register.error} />}
      <button type="submit" className="button button-primary" disabled={register.isPending}>
        {t('devices.register.submit')}
      </button>
    </form>
  );
}
