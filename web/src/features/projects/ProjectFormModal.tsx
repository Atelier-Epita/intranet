import { useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { type ReactNode, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createProject, getProject, updateProject } from '../../api/projects';
import type { Project, ProjectModule } from '../../api/projectTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { FormModal } from '../../components/form/FormModal';
import { TextAreaField, TextInput } from '../../components/form/fields';
import { useFormSave } from '../../components/form/useFormSave';
import { Notice } from '../../components/Notice';
import { Skeleton } from '../../components/Skeleton';
import { Permissions } from '../../lib/permissions';
import { SiteField } from '../common/SiteField';
import { PartyPicker } from '../finance/pickers';
import { ModulesField } from './ModulesField';
import { defaultPreset, moduleNames, modulesFor } from './modules';
import { PresetChoice } from './presets/PresetChoice';
import { usePresets } from './presets/queries';
import { capable, parseTags, projectKeys } from './queries';

export interface ProjectValues {
  name: string;
  description: string;
  site_id: string;
  customer_id: string;
  tags: string;
  modules: ProjectModule[];
}

export const EMPTY_PROJECT: ProjectValues = {
  name: '',
  description: '',
  site_id: '',
  customer_id: '',
  tags: '',
  modules: [],
};

export function valuesOf(p: Project): ProjectValues {
  return {
    name: p.name,
    description: p.description,
    site_id: p.site_id,
    customer_id: p.customer_id ?? '',
    tags: p.tags.join(', '),
    modules: p.modules,
  };
}

/** Client-side validation mirroring the server rules. */
export function validateProject(v: Omit<ProjectValues, 'modules'>): Record<string, string> {
  const errors: Record<string, string> = {};
  const name = v.name.trim();
  if (!name) errors.name = 'required';
  else if (name.length > 200) errors.name = 'max';
  if (v.description.length > 5000) errors.description = 'max';
  if (!v.site_id) errors.site_id = 'required';
  const tags = parseTags(v.tags);
  if (tags.length > 20 || tags.some((t) => t.length > 32)) errors.tags = 'max';
  return errors;
}

export interface ProjectFormModalProps {
  /** Project to edit; omitted to create one. */
  projectId?: string;
  onClose: () => void;
  onSaved: (project: Project) => void;
}

/**
 * Project creation / edition form in a modal (the status has its own actions). A creation starts
 * with the choice of a preset, the usual one selected, when there are several.
 */
export function ProjectFormModal({ projectId, onClose, onSaved }: ProjectFormModalProps) {
  const { t } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const editing = projectId !== undefined;
  const query = useQuery({
    queryKey: projectKeys.detail(projectId ?? ''),
    queryFn: ({ signal }) => getProject(projectId ?? '', signal),
    enabled: editing,
  });
  const project = editing ? query.data : undefined;
  const [v, setValues] = useState<ProjectValues | null>(editing ? null : EMPTY_PROJECT);
  if (!v && project && capable(project, 'update')) setValues(valuesOf(project));
  // Without presets (error, or none), the server applies its default one.
  const presetQuery = usePresets(!editing);
  const presets = editing ? [] : (presetQuery.data ?? []).filter((p) => p.purpose === 'general');
  const [presetId, setPresetId] = useState('');
  const preset = presets.find((p) => p.id === presetId) ?? defaultPreset(presets);
  const [chosen, setChosen] = useState(false);
  const choosing = !editing && !chosen && (presetQuery.isPending || presets.length > 1);
  const { errors, modal } = useFormSave({
    validate: () => (v ? { input: v, errors: validateProject(v) } : {}),
    save: (values: ProjectValues) => {
      const common = {
        name: values.name.trim(),
        description: values.description.trim(),
        tags: parseTags(values.tags),
      };
      return project
        ? updateProject(project.id, {
            ...common,
            customer_id: values.customer_id.trim(),
            modules: values.modules.join() === project.modules.join() ? undefined : values.modules,
          })
        : createProject({
            ...common,
            site_id: values.site_id,
            customer_id: values.customer_id.trim() || undefined,
            preset_id: preset?.id,
          });
    },
    invalidate: [projectKeys.lists()],
    success: (saved) => (editing ? t('common.saved') : t('projects.created', { name: saved.name })),
    onSaved: (saved) => {
      client.setQueryData(projectKeys.detail(saved.id), saved);
      onSaved(saved);
    },
  });

  const set = (key: Exclude<keyof ProjectValues, 'modules'>, value: string) =>
    v && setValues({ ...v, [key]: value });
  const hidden = project?.modules.filter((m) => !v?.modules.includes(m)) ?? [];
  let body: ReactNode;
  if (choosing) {
    body = presetQuery.isPending ? (
      <Skeleton lines={6} />
    ) : (
      <PresetChoice presets={presets} value={preset?.id ?? ''} onChange={setPresetId} />
    );
  } else if (v) {
    body = (
      <>
        {preset && presets.length > 1 && (
          <p className="text-tertiary flex flex-wrap items-center gap-x-3 text-sm">
            {t('projects.presets.current', { name: preset.name })}
            <Button color="link-color" size="sm" onPress={() => setChosen(false)}>
              {t('projects.presets.change')}
            </Button>
          </p>
        )}
        <TextInput
          label={t('projects.fields.name')}
          value={v.name}
          onChange={(name) => set('name', name)}
          maxLength={200}
          error={errors.name}
          isRequired
        />
        <SiteField
          defaultToMember={!editing}
          placeholder={t('projects.chooseSite')}
          value={v.site_id}
          onChange={(site) => set('site_id', site)}
          isDisabled={editing}
          error={errors.site_id}
          isRequired
        />
        <TextAreaField
          label={t('projects.fields.description')}
          value={v.description}
          onChange={(description) => set('description', description)}
          rows={5}
          maxLength={5000}
          error={errors.description}
        />
        <TextInput
          label={t('projects.fields.tags')}
          hint={t('projects.fields.tagsHint')}
          value={v.tags}
          onChange={(tags) => set('tags', tags)}
          error={errors.tags}
        />
        {(can(Permissions.customerRead) || v.customer_id) && (
          <PartyPicker
            party="customers"
            label={t('projects.fields.customer')}
            hint={t('projects.fields.customerHint')}
            value={v.customer_id}
            onChange={(customer) => set('customer_id', customer)}
            error={errors.customer_id}
            isDisabled={!can(Permissions.customerRead)}
          />
        )}
        {project && (
          <ModulesField
            value={v.modules}
            onChange={(modules) => setValues({ ...v, modules })}
            available={modulesFor(project)}
          />
        )}
        {project && hidden.length > 0 && (
          <Notice role="status">
            {t('projects.modules.kept', { modules: moduleNames(t, hidden) })}
          </Notice>
        )}
      </>
    );
  } else if (query.isError) {
    body = <ProblemAlert error={query.error} onRetry={() => query.refetch()} />;
  } else if (project) {
    body = (
      <p role="alert" className="text-error-primary text-sm">
        {t('problem.forbidden')}
      </p>
    );
  } else {
    body = <Skeleton lines={6} />;
  }

  return (
    <FormModal
      onClose={onClose}
      title={editing ? t('projects.editTitle') : t('projects.createTitle')}
      description={choosing ? t('projects.presets.choose') : undefined}
      {...modal}
      onSubmit={choosing ? () => !presetQuery.isPending && setChosen(true) : modal.onSubmit}
      submitLabel={
        editing ? undefined : t(choosing ? 'projects.presets.next' : 'projects.createSubmit')
      }
    >
      {body}
    </FormModal>
  );
}
