import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { registerDevice } from '../../api/devices';
import {
  DEVICE_KINDS,
  type DeviceCredentials,
  type DeviceInput,
  type DeviceKind,
} from '../../api/deviceTypes';
import { mergeFieldErrors } from '../../components/form/errors';
import { FormModal } from '../../components/form/FormModal';
import { SelectField, TextInput } from '../../components/form/fields';
import { AppModal } from '../../components/overlay/AppModal';
import { toast } from '../../components/toast';
import { useSites } from '../members/queries';
import { AgentSetup } from './AgentSetup';
import { LocationField } from './pickers';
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

export interface RegisterModalProps {
  onClose: () => void;
  /** Opens the registered device (replaces the modal). */
  onOpenDevice: (id: string) => void;
}

/** Registers a device, then shows its API key once with the agent setup instructions. */
export function RegisterModal({ onClose, onOpenDevice }: RegisterModalProps) {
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
    onSuccess: () => {
      toast.success(t('devices.register.done'));
      void client.invalidateQueries({ queryKey: deviceKeys.all });
    },
  });
  const onOpenChange = (open: boolean) => !open && onClose();

  if (register.data)
    return <Credentials creds={register.data} onClose={onClose} onOpen={onOpenDevice} />;

  function submit() {
    const { input, errors: found } = registerInput(v);
    setErrors(found);
    if (input) register.mutate(input);
  }

  const fieldErrors = mergeFieldErrors(errors, register.error);
  return (
    <FormModal
      isOpen
      onOpenChange={onOpenChange}
      title={t('devices.register.title')}
      onSubmit={submit}
      isSubmitting={register.isPending}
      error={register.error}
      submitLabel={t('devices.register.submit')}
    >
      <SelectField
        label={t('devices.fields.kind')}
        isRequired
        value={v.kind}
        onChange={(kind) => set({ kind: kind as DeviceKind })}
        options={DEVICE_KINDS.map((k) => ({ id: k, label: t(`devices.kinds.${k}`) }))}
      />
      <TextInput
        label={t('devices.fields.name')}
        isRequired
        maxLength={100}
        value={v.name}
        onChange={(name) => set({ name })}
        error={fieldErrors.name}
      />
      <SelectField
        label={t('devices.fields.site')}
        isRequired
        value={v.site_id}
        onChange={(site_id) => set({ site_id, location_id: '' })}
        options={(sites.data ?? []).map((s) => ({ id: s.id, label: s.name }))}
        error={fieldErrors.site_id}
      />
      {v.site_id && (
        <LocationField
          key={v.site_id}
          site={v.site_id}
          value={v.location_id}
          onChange={(location_id) => set({ location_id })}
        />
      )}
      <TextInput
        label={t('devices.fields.model')}
        maxLength={100}
        value={v.model}
        onChange={(model) => set({ model })}
        error={fieldErrors.model}
      />
    </FormModal>
  );
}

interface CredentialsProps {
  creds: DeviceCredentials;
  onClose: () => void;
  onOpen?: (id: string) => void;
}

/** API key of a registered (or rotated) device, shown once, with the agent instructions. */
export function Credentials({ creds, onClose, onOpen }: CredentialsProps) {
  const { t } = useTranslation();
  return (
    <AppModal
      isOpen
      isDismissable={false}
      onOpenChange={(open) => !open && onClose()}
      title={t('devices.setup.modalTitle')}
      size="lg"
      footer={(close) => (
        <>
          {onOpen && (
            <Button color="secondary" size="md" onPress={() => onOpen(creds.device.id)}>
              {t('devices.register.open')}
            </Button>
          )}
          <Button size="md" onPress={close}>
            {t('devices.setup.done')}
          </Button>
        </>
      )}
    >
      <AgentSetup device={creds.device} apiKey={creds.api_key} />
    </AppModal>
  );
}
