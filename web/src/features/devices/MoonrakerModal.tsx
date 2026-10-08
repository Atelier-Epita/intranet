import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Lock01 } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { putMoonraker } from '../../api/devices';
import type { Device, MoonrakerInput } from '../../api/deviceTypes';
import { mergeFieldErrors } from '../../components/form/errors';
import { FormModal } from '../../components/form/FormModal';
import { CheckboxField, TextInput, ToggleField } from '../../components/form/fields';
import { toast } from '../../components/toast';
import { ItemPicker } from './pickers';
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

/** Moonraker settings of a 3D printer (sensitive: the API key is write-only, never shown). */
export function MoonrakerModal({ device, onClose }: { device: Device; onClose: () => void }) {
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
    onSuccess: (next) => {
      toast.success(t('devices.moonraker.saved'));
      client.setQueryData(deviceKeys.detail(device.id), next);
      onClose();
    },
  });

  function submit() {
    const { input, errors: found } = moonrakerInput(v);
    setErrors(found);
    if (input) save.mutate(input);
  }

  const fieldErrors = mergeFieldErrors(errors, save.error);
  return (
    <FormModal
      isOpen
      onOpenChange={(open) => !open && onClose()}
      title={t('devices.moonraker.title')}
      onSubmit={submit}
      isSubmitting={save.isPending}
      error={save.error}
    >
      <p
        role="note"
        className="flex items-start gap-2 rounded-lg bg-warning-primary px-3 py-2 text-sm text-warning-primary ring-1 ring-warning-secondary"
      >
        <Lock01 className="mt-0.5 size-4 shrink-0" aria-hidden="true" />
        {t('devices.moonraker.sensitive')}
      </p>
      <TextInput
        label={t('devices.moonraker.url')}
        type="url"
        isRequired
        value={v.url}
        onChange={(url) => set({ url })}
        hint="http://imprimante.local:7125"
        error={fieldErrors.url}
      />
      <ToggleField
        label={t('devices.moonraker.enabled')}
        checked={v.enabled}
        onChange={(enabled) => set({ enabled })}
      />
      <TextInput
        label={t('devices.moonraker.apiKey')}
        type="password"
        autoComplete="new-password"
        value={v.apiKey}
        isDisabled={v.clearKey}
        onChange={(apiKey) => set({ apiKey })}
        hint={m.has_api_key ? t('devices.moonraker.keyStored') : t('devices.moonraker.noKey')}
        error={fieldErrors.api_key}
      />
      {m.has_api_key && (
        <CheckboxField
          label={t('devices.moonraker.clearKey')}
          checked={v.clearKey}
          onChange={(clearKey) => set({ clearKey, apiKey: '' })}
        />
      )}
      <ItemPicker
        label={t('devices.moonraker.filament')}
        hint={t('devices.moonraker.filamentHint')}
        site={device.site_id}
        value={v.itemId}
        onChange={(itemId) => set({ itemId })}
      />
      <TextInput
        label={t('devices.moonraker.gramsPerMeter')}
        inputMode="decimal"
        value={v.gramsPerMeter}
        onChange={(gramsPerMeter) => set({ gramsPerMeter })}
        hint="2.98"
        error={fieldErrors.grams_per_meter}
      />
    </FormModal>
  );
}
