import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { updateDevice } from '../../api/devices';
import type { Device } from '../../api/deviceTypes';
import { mergeFieldErrors } from '../../components/form/errors';
import { FormModal } from '../../components/form/FormModal';
import { TextInput, ToggleField } from '../../components/form/fields';
import { toast } from '../../components/toast';
import { deviceKeys } from './queries';

/** Edition of a device: name, model and disabled flag (optimistic version check). */
export function DeviceEditModal({ device, onClose }: { device: Device; onClose: () => void }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const [name, setName] = useState(device.name);
  const [model, setModel] = useState(device.model ?? '');
  const [disabled, setDisabled] = useState(device.status === 'disabled');
  const [errors, setErrors] = useState<Record<string, string>>({});
  const save = useMutation({
    mutationFn: () =>
      updateDevice(device.id, {
        name: name.trim(),
        model: model.trim(),
        disabled,
        version: device.version,
      }),
    onSuccess: (next) => {
      toast.success(t('devices.settings.saved'));
      client.setQueryData(deviceKeys.detail(device.id), next);
      void client.invalidateQueries({ queryKey: deviceKeys.lists() });
      onClose();
    },
  });

  function submit() {
    if (!name.trim()) {
      setErrors({ name: 'required' });
      return;
    }
    setErrors({});
    save.mutate();
  }

  const fieldErrors = mergeFieldErrors(errors, save.error);
  return (
    <FormModal
      isOpen
      onOpenChange={(open) => !open && onClose()}
      title={t('devices.settings.title')}
      onSubmit={submit}
      isSubmitting={save.isPending}
      error={save.error}
    >
      <TextInput
        label={t('devices.fields.name')}
        isRequired
        maxLength={100}
        value={name}
        onChange={setName}
        error={fieldErrors.name}
      />
      <TextInput
        label={t('devices.fields.model')}
        maxLength={100}
        value={model}
        onChange={setModel}
        error={fieldErrors.model}
      />
      <ToggleField
        label={t('devices.settings.disabled')}
        checked={disabled}
        onChange={setDisabled}
      />
    </FormModal>
  );
}
