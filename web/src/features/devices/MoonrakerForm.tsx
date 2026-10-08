import { useMutation, useQueryClient } from '@tanstack/react-query';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { putMoonraker } from '../../api/devices';
import type { Device, MoonrakerInput } from '../../api/deviceTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { Field } from '../../components/Field';
import { serverFieldErrors } from '../../lib/forms';
import { StockItemPicker } from '../finance/StockItemPicker';
import { deviceKeys, validMoonrakerUrl } from './queries';

export interface MoonrakerValues {
  url: string;
  enabled: boolean;
  apiKey: string;
  clearKey: boolean;
  itemId: string;
  gramsPerMeter: string;
}

/** Validates the Moonraker settings; the API key is sent only when typed (or cleared). */
export function moonrakerInput(v: MoonrakerValues): {
  input?: MoonrakerInput;
  errors: Record<string, string>;
} {
  const errors: Record<string, string> = {};
  const url = v.url.trim();
  if (!url) errors.url = 'required';
  else if (!validMoonrakerUrl(url)) errors.url = 'url';
  const gpm = v.gramsPerMeter.trim() ? Number(v.gramsPerMeter.replace(',', '.')) : undefined;
  if (gpm !== undefined && !(gpm > 0 && gpm < 1000)) errors.grams_per_meter = 'range';
  if (Object.keys(errors).length > 0) return { errors };
  const input: MoonrakerInput = { url, enabled: v.enabled, filament_item_id: v.itemId };
  if (gpm !== undefined) input.grams_per_meter = gpm;
  if (v.clearKey) input.api_key = '';
  else if (v.apiKey) input.api_key = v.apiKey;
  return { errors, input };
}

/** Moonraker settings of a 3D printer (sensitive: the API key is write-only). */
export function MoonrakerForm({ device }: { device: Device }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const m = device.moonraker ?? {};
  const [v, setV] = useState<MoonrakerValues>({
    url: m.url ?? '',
    enabled: m.enabled ?? true,
    apiKey: '',
    clearKey: false,
    itemId: m.filament_item_id ?? '',
    gramsPerMeter: m.grams_per_meter ? String(m.grams_per_meter) : '',
  });
  const [errors, setErrors] = useState<Record<string, string>>({});
  const set = (patch: Partial<MoonrakerValues>) => setV((cur) => ({ ...cur, ...patch }));
  const save = useMutation({
    mutationFn: (input: MoonrakerInput) => putMoonraker(device.id, input),
    onSuccess: () => {
      set({ apiKey: '', clearKey: false });
      void client.invalidateQueries({ queryKey: deviceKeys.detail(device.id) });
    },
    onError: (err) => setErrors(serverFieldErrors(err)),
  });

  function submit(e: FormEvent) {
    e.preventDefault();
    const { input, errors: found } = moonrakerInput(v);
    setErrors(found);
    if (input) save.mutate(input);
  }

  return (
    <form onSubmit={submit} noValidate aria-labelledby="moonraker-title" autoComplete="off">
      <h3 id="moonraker-title">{t('devices.moonraker.title')}</h3>
      <p className="muted hint">{t('devices.moonraker.sensitive')}</p>
      <Field
        name="url"
        label={t('devices.moonraker.url')}
        required
        error={errors.url}
        hint="http://imprimante.local:7125"
      >
        {(a) => (
          <input
            {...a}
            className="input"
            type="url"
            value={v.url}
            onChange={(e) => set({ url: e.target.value })}
          />
        )}
      </Field>
      <label className="choice">
        <input
          type="checkbox"
          checked={v.enabled}
          onChange={(e) => set({ enabled: e.target.checked })}
        />{' '}
        {t('devices.moonraker.enabled')}
      </label>
      <Field
        name="api_key"
        label={t('devices.moonraker.apiKey')}
        error={errors.api_key}
        hint={m.has_api_key ? t('devices.moonraker.keyStored') : t('devices.moonraker.noKey')}
      >
        {(a) => (
          <input
            {...a}
            className="input"
            type="password"
            autoComplete="new-password"
            value={v.apiKey}
            disabled={v.clearKey}
            onChange={(e) => set({ apiKey: e.target.value })}
          />
        )}
      </Field>
      {m.has_api_key && (
        <label className="choice">
          <input
            type="checkbox"
            checked={v.clearKey}
            onChange={(e) => set({ clearKey: e.target.checked, apiKey: '' })}
          />{' '}
          {t('devices.moonraker.clearKey')}
        </label>
      )}
      <fieldset className="field">
        <legend>{t('devices.moonraker.filament')}</legend>
        <p className="muted hint">{t('devices.moonraker.filamentHint')}</p>
        <StockItemPicker
          value={v.itemId}
          site={device.site_id}
          line={1}
          onChange={(itemId) => set({ itemId })}
        />
      </fieldset>
      <Field
        name="grams_per_meter"
        label={t('devices.moonraker.gramsPerMeter')}
        error={errors.grams_per_meter}
        hint="2.98"
      >
        {(a) => (
          <input
            {...a}
            className="input"
            inputMode="decimal"
            value={v.gramsPerMeter}
            onChange={(e) => set({ gramsPerMeter: e.target.value })}
          />
        )}
      </Field>
      {save.isSuccess && (
        <p role="status" className="success">
          {t('devices.moonraker.saved')}
        </p>
      )}
      {save.isError && <ProblemAlert error={save.error} />}
      <button type="submit" className="button button-primary" disabled={save.isPending}>
        {t('common.save')}
      </button>
    </form>
  );
}
