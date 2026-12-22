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
import { FormModal } from '../../components/form/FormModal';
import { SelectField, TextInput } from '../../components/form/fields';
import { bindFields, useFormValues } from '../../components/form/formValues';
import { useFormSave } from '../../components/form/useFormSave';
import { AppModal } from '../../components/overlay/AppModal';
import { SiteField } from '../common/SiteField';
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
  const [v, set] = useFormValues<RegisterValues>({
    kind: 'label_printer',
    name: '',
    site_id: '',
    location_id: '',
    model: '',
  });
  const [creds, setCreds] = useState<DeviceCredentials>();
  const { errors, modal } = useFormSave({
    validate: () => registerInput(v),
    save: registerDevice,
    invalidate: [deviceKeys.all],
    success: t('devices.register.done'),
    onSaved: setCreds,
  });

  if (creds) return <Credentials creds={creds} onClose={onClose} onOpen={onOpenDevice} />;
  const field = bindFields(v, set, errors);

  return (
    <FormModal
      {...modal}
      onClose={onClose}
      title={t('devices.register.title')}
      submitLabel={t('devices.register.submit')}
    >
      <SelectField
        label={t('devices.fields.kind')}
        isRequired
        value={v.kind}
        onChange={(kind) => set({ kind: kind as DeviceKind })}
        options={DEVICE_KINDS.map((k) => ({ id: k, label: t(`devices.kinds.${k}`) }))}
      />
      <TextInput label={t('devices.fields.name')} isRequired maxLength={100} {...field('name')} />
      <SiteField
        defaultToMember
        label={t('devices.fields.site')}
        isRequired
        value={v.site_id}
        onChange={(site_id) => set({ site_id, location_id: '' })}
        error={errors.site_id}
      />
      {v.site_id && <LocationField key={v.site_id} site={v.site_id} {...field('location_id')} />}
      <TextInput label={t('devices.fields.model')} maxLength={100} {...field('model')} />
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
      onClose={onClose}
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
