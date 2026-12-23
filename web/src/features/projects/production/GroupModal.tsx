import { useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createItemGroup } from '../../../api/projectProduction';
import { FormModal } from '../../../components/form/FormModal';
import { TextInput } from '../../../components/form/fields';
import { useFormSave } from '../../../components/form/useFormSave';
import { useProductionState } from './ProductionContext';
import { refreshProduction } from './queries';

/** Name of a new group made of the picked units. */
export function GroupModal({ project, onClose }: { project: string; onClose: () => void }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const { selected, clear } = useProductionState();
  const [name, setName] = useState('');
  const form = useFormSave({
    validate: () => ({
      input: name.trim(),
      errors: { name: name.trim() ? undefined : 'required' },
    }),
    save: (input) => createItemGroup(project, input, [...selected.keys()]),
    success: t('projects.production.group.created'),
    onSaved: () => {
      onClose();
      clear();
      void refreshProduction(client, project);
    },
  });
  return (
    <FormModal
      onClose={onClose}
      title={t('projects.production.group.open')}
      description={t('projects.production.group.hint', { count: selected.size })}
      submitLabel={t('projects.production.group.open')}
      {...form.modal}
    >
      <TextInput
        label={t('projects.production.group.name')}
        value={name}
        onChange={setName}
        error={form.errors.name}
        isRequired
        autoFocus
        maxLength={120}
      />
    </FormModal>
  );
}
