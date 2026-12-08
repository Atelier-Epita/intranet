import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { type ReactNode, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createProject, getProject, updateProject } from '../../api/projects';
import type { Project } from '../../api/projectTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { mergeFieldErrors } from '../../components/form/errors';
import { FormModal } from '../../components/form/FormModal';
import { TextAreaField, TextInput } from '../../components/form/fields';
import { Skeleton } from '../../components/Skeleton';
import { toast } from '../../components/toast';
import { SiteField } from '../common/SiteField';
import { capable, parseTags, projectKeys } from './queries';

const ULID = /^[0-9A-HJKMNP-TV-Z]{26}$/;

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
  if (v.customer_id.trim() && !ULID.test(v.customer_id.trim())) errors.customer_id = 'invalid';
  const tags = parseTags(v.tags);
  if (tags.length > 20 || tags.some((t) => t.length > 32)) errors.tags = 'max';
  return errors;
}

export interface ProjectFormModalProps {
  /** Project to edit; omitted to create one. */
  projectId?: string;
  onClose: () => void;
  onSaved: (project: Project) => void;
  /** Wording of a creation made from another module, for instance an order. */
  labels?: { title: string; submit: string; created: (name: string) => string };
}

/** Project creation / edition form in a modal (details only; the status has its own actions). */
export function ProjectFormModal(props: ProjectFormModalProps) {
  const { projectId, onClose, onSaved, labels } = props;
  const { t } = useTranslation();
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
  const [errors, setErrors] = useState<Record<string, string>>({});
  const mutation = useMutation({
    mutationFn: (values: ProjectValues) => {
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
    onSuccess: (saved) => {
      client.setQueryData(projectKeys.detail(saved.id), saved);
      void client.invalidateQueries({ queryKey: projectKeys.lists() });
      const created = labels?.created(saved.name) ?? t('projects.created', { name: saved.name });
      toast.success(editing ? t('common.saved') : created);
      onSaved(saved);
    },
  });
  const fieldErrors = mergeFieldErrors(errors, mutation.error);

  function submit() {
    if (!v) return;
    const found = validateProject(v);
    setErrors(found);
    if (Object.keys(found).length === 0) mutation.mutate(v);
  }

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
          error={fieldErrors.name}
          isRequired
        />
        <SiteField
          defaultToMember={!editing}
          label={t('projects.fields.site')}
          placeholder={t('projects.chooseSite')}
          value={v.site_id}
          onChange={(site) => set('site_id', site)}
          isDisabled={editing}
          error={fieldErrors.site_id}
          isRequired
        />
        <TextAreaField
          label={t('projects.fields.description')}
          value={v.description}
          onChange={(description) => set('description', description)}
          rows={5}
          maxLength={5000}
          error={fieldErrors.description}
        />
        <TextInput
          label={t('projects.fields.tags')}
          hint={t('projects.fields.tagsHint')}
          value={v.tags}
          onChange={(tags) => set('tags', tags)}
          error={fieldErrors.tags}
        />
        <TextInput
          label={t('projects.fields.customer')}
          hint={t('projects.fields.customerHint')}
          value={v.customer_id}
          onChange={(customer) => set('customer_id', customer)}
          error={fieldErrors.customer_id}
        />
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
      isOpen
      onOpenChange={(open) => !open && onClose()}
      title={editing ? t('projects.editTitle') : (labels?.title ?? t('projects.createTitle'))}
      onSubmit={submit}
      isSubmitting={mutation.isPending}
      error={mutation.error}
      submitLabel={editing ? undefined : (labels?.submit ?? t('projects.createSubmit'))}
    >
      {body}
    </FormModal>
  );
}
