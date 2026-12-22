import { useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { updateDevice } from '../../api/devices';
import type { Device } from '../../api/deviceTypes';
import { FormModal } from '../../components/form/FormModal';
import { TextInput, ToggleField } from '../../components/form/fields';
import { useFormSave } from '../../components/form/useFormSave';
import { deviceKeys } from './queries';

/** Edition of a device: name, model and disabled flag (optimistic version check). */
export function DeviceEditModal({ device, onClose }: { device: Device; onClose: () => void }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const [name, setName] = useState(device.name);
  const [model, setModel] = useState(device.model ?? '');
  const [disabled, setDisabled] = useState(device.status === 'disabled');
  const { errors, modal } = useFormSave({
    validate: () => ({
      input: { name: name.trim(), model: model.trim(), disabled, version: device.version },
      errors: { name: name.trim() ? undefined : 'required' },
    }),
    save: (patch) => updateDevice(device.id, patch),
    invalidate: [deviceKeys.lists()],
    success: t('devices.settings.saved'),
    onSaved: (next) => {
      client.setQueryData(deviceKeys.detail(device.id), next);
      onClose();
    },
  });
  return (
    <FormModal {...modal} onClose={onClose} title={t('devices.settings.title')}>
      <TextInput
        label={t('devices.fields.name')}
        isRequired
        maxLength={100}
        value={name}
        onChange={setName}
        error={errors.name}
      />
      <TextInput
        label={t('devices.fields.model')}
        maxLength={100}
        value={model}
        onChange={setModel}
        error={errors.model}
      />
      <ToggleField
        label={t('devices.settings.disabled')}
        checked={disabled}
        onChange={setDisabled}
      />
    </FormModal>
  );
}
