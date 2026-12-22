import { useQuery, useQueryClient } from '@tanstack/react-query';
import { type ReactNode, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createProject, getProject, updateProject } from '../../api/projects';
import type { Project } from '../../api/projectTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { FormModal } from '../../components/form/FormModal';
import { TextAreaField, TextInput } from '../../components/form/fields';
import { useFormSave } from '../../components/form/useFormSave';
import { Skeleton } from '../../components/Skeleton';
import { Permissions } from '../../lib/permissions';
import { SiteField } from '../common/SiteField';
import { PartyPicker } from '../finance/pickers';
import { capable, parseTags, projectKeys } from './queries';

export interface ProjectValues {
  name: string;
  description: string;
  site_id: string;
  customer_id: string;
  tags: string;
}

export const EMPTY_PROJECT: ProjectValues = {
  name: '',
  description: '',
  site_id: '',
  customer_id: '',
  tags: '',
};

export function valuesOf(p: Project): ProjectValues {
  return {
    name: p.name,
    description: p.description,
    site_id: p.site_id,
    customer_id: p.customer_id ?? '',
    tags: p.tags.join(', '),
  };
}

/** Client-side validation mirroring the server rules. */
export function validateProject(v: ProjectValues): Record<string, string> {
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

/** Project creation / edition form in a modal (details only; the status has its own actions). */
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
  const { errors, modal } = useFormSave({
    validate: () => (v ? { input: v, errors: validateProject(v) } : {}),
    save: (values: ProjectValues) => {
      const common = {
        name: values.name.trim(),
        description: values.description.trim(),
        tags: parseTags(values.tags),
      };
      return project
        ? updateProject(project.id, { ...common, customer_id: values.customer_id.trim() })
        : createProject({
            ...common,
            site_id: values.site_id,
            customer_id: values.customer_id.trim() || undefined,
          });
    },
    invalidate: [projectKeys.lists()],
    success: (saved) => (editing ? t('common.saved') : t('projects.created', { name: saved.name })),
    onSaved: (saved) => {
      client.setQueryData(projectKeys.detail(saved.id), saved);
      onSaved(saved);
    },
  });

  const set = (key: keyof ProjectValues, value: string) => v && setValues({ ...v, [key]: value });
  let body: ReactNode;
  if (v) {
    body = (
      <>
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
      {...modal}
      submitLabel={editing ? undefined : t('projects.createSubmit')}
    >
      {body}
    </FormModal>
  );
}
