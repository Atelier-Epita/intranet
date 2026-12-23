import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createProjectPreset, updateProjectPreset } from '../../../api/projects';
import {
  PRESET_PURPOSES,
  PROJECT_MODULES,
  type PresetPurpose,
  type ProjectModule,
  type ProjectPreset,
} from '../../../api/projectTypes';
import { FormModal } from '../../../components/form/FormModal';
import {
  CheckboxField,
  SelectField,
  TextAreaField,
  TextInput,
} from '../../../components/form/fields';
import { useFormSave } from '../../../components/form/useFormSave';
import { ModulesField } from '../ModulesField';
import { PresetNeeds } from './PresetNeeds';
import { type PresetValues, presetInput, presetValues } from './presetForm';
import { presetKeys } from './queries';

export interface PresetFormModalProps {
  /** Preset to edit; omitted to create one, at `position`. */
  preset?: ProjectPreset;
  position: number;
  onClose: () => void;
}

/** What the projects made from a preset start with. */
export function PresetFormModal({ preset, position, onClose }: PresetFormModalProps) {
  const { t } = useTranslation();
  const [v, setValues] = useState(() => presetValues(preset, position));
  const set = (change: Partial<PresetValues>) => setValues({ ...v, ...change });
  const { errors, modal } = useFormSave({
    validate: () => presetInput(v),
    save: (input: ReturnType<typeof presetInput>['input']) =>
      preset
        ? updateProjectPreset(preset.id, { ...input, version: preset.version })
        : createProjectPreset(input),
    invalidate: [presetKeys.all],
    onSaved: onClose,
  });
  // Projects without an order have nothing to produce.
  const available = PROJECT_MODULES.filter((m) => m !== 'production' || v.purpose === 'sales');
  function setPurpose(purpose: PresetPurpose) {
    set({
      purpose,
      modules: purpose === 'sales' ? v.modules : v.modules.filter((m) => m !== 'production'),
    });
  }
  const opening = v.modules.find((m) => m === v.default_module) ?? 'overview';
  return (
    <FormModal
      onClose={onClose}
      title={t(preset ? 'projects.presets.edit' : 'projects.presets.create')}
      {...modal}
    >
      <TextInput
        label={t('projects.fields.name')}
        value={v.name}
        onChange={(name) => set({ name })}
        error={errors.name}
        maxLength={100}
        isRequired
      />
      <TextAreaField
        label={t('projects.fields.description')}
        value={v.description}
        onChange={(description) => set({ description })}
        error={errors.description}
        maxLength={500}
        rows={2}
      />
      <SelectField
        label={t('projects.presets.purpose')}
        hint={t(`projects.presets.purposeHints.${v.purpose}`)}
        value={v.purpose}
        onChange={(p) => setPurpose(p as PresetPurpose)}
        options={PRESET_PURPOSES.map((p) => ({
          id: p,
          label: t(`projects.presets.purposes.${p}`),
        }))}
        error={errors.purpose}
        // Its purpose would be left without a default one.
        isDisabled={preset?.is_default}
      />
      <ModulesField
        value={v.modules}
        onChange={(modules) => set({ modules })}
        available={available}
        hint={t('projects.presets.modulesHint')}
      />
      <SelectField
        label={t('projects.presets.opening')}
        value={opening}
        onChange={(m) => set({ default_module: m === 'overview' ? '' : (m as ProjectModule) })}
        options={(['overview', ...v.modules] as const).map((m) => ({
          id: m,
          label: t(`projects.tabs.${m}`),
        }))}
        error={errors.default_module}
      />
      <TextInput
        label={t('projects.fields.tags')}
        hint={t('projects.fields.tagsHint')}
        value={v.tags}
        onChange={(tags) => set({ tags })}
        error={errors.tags}
      />
      <PresetNeeds value={v.needs} onChange={(needs) => set({ needs })} errors={errors} />
      <CheckboxField
        label={t('projects.presets.default')}
        hint={t(preset?.is_default ? 'projects.presets.isDefault' : 'projects.presets.defaultHint')}
        checked={v.is_default}
        onChange={(is_default) => set({ is_default })}
        isDisabled={preset?.is_default}
      />
    </FormModal>
  );
}
