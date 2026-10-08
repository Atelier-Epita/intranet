import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Link, useNavigate } from '@tanstack/react-router';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createProject, getProject, updateProject } from '../../api/projects';
import type { Project } from '../../api/projectTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { Field } from '../../components/Field';
import { serverFieldErrors } from '../../lib/forms';
import { useSites } from '../members/queries';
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

/** Project creation page. */
export function ProjectCreatePage() {
  const { t } = useTranslation();
  return (
    <section aria-labelledby="project-form-title">
      <div className="page-header">
        <h1 id="project-form-title">{t('projects.createTitle')}</h1>
        <Link to="/app/projects">{t('projects.backToList')}</Link>
      </div>
      <ProjectForm initial={EMPTY_PROJECT} />
    </section>
  );
}

/** Project edition page (details only; the status has its own actions). */
export function ProjectEditPage({ projectId }: { projectId: string }) {
  const { t } = useTranslation();
  const query = useQuery({
    queryKey: projectKeys.detail(projectId),
    queryFn: ({ signal }) => getProject(projectId, signal),
  });
  return (
    <section aria-labelledby="project-form-title">
      <div className="page-header">
        <h1 id="project-form-title">{t('projects.editTitle')}</h1>
        <Link to="/app/projects/$projectId" params={{ projectId }}>
          {t('projects.backToProject')}
        </Link>
      </div>
      <QueryState query={query} lines={6}>
        {(project) =>
          capable(project, 'update') ? (
            <ProjectForm key={project.version} initial={valuesOf(project)} project={project} />
          ) : (
            <p className="alert">{t('problem.forbidden')}</p>
          )
        }
      </QueryState>
    </section>
  );
}

function ProjectForm({ initial, project }: { initial: ProjectValues; project?: Project }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const navigate = useNavigate();
  const sites = useSites();
  const [v, setValues] = useState(initial);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const set = (key: keyof ProjectValues, value: string) => setValues({ ...v, [key]: value });
  const mutation = useMutation({
    mutationFn: () => {
      const common = {
        name: v.name.trim(),
        description: v.description.trim(),
        tags: parseTags(v.tags),
      };
      return project
        ? updateProject(project.id, { ...common, customer_id: v.customer_id.trim() })
        : createProject({
            ...common,
            site_id: v.site_id,
            customer_id: v.customer_id.trim() || undefined,
          });
    },
    onSuccess: (saved) => {
      client.setQueryData(projectKeys.detail(saved.id), saved);
      void client.invalidateQueries({ queryKey: projectKeys.lists() });
      void navigate({ to: '/app/projects/$projectId', params: { projectId: saved.id } });
    },
    onError: (err) => setErrors(serverFieldErrors(err)),
  });

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    const found = validateProject(v);
    setErrors(found);
    if (Object.keys(found).length === 0) mutation.mutate();
  }

  return (
    <form noValidate onSubmit={onSubmit} className="form-grid">
      <Field name="name" label={t('projects.fields.name')} error={errors.name} required>
        {(a11y) => (
          <input
            {...a11y}
            className="input"
            maxLength={200}
            required
            value={v.name}
            onChange={(e) => set('name', e.target.value)}
          />
        )}
      </Field>
      <Field name="site_id" label={t('projects.fields.site')} error={errors.site_id} required>
        {(a11y) => (
          <select
            {...a11y}
            className="input"
            required
            disabled={Boolean(project)}
            value={v.site_id}
            onChange={(e) => set('site_id', e.target.value)}
          >
            <option value="">{t('projects.chooseSite')}</option>
            {sites.data?.map((s) => (
              <option key={s.id} value={s.id}>
                {s.name}
              </option>
            ))}
          </select>
        )}
      </Field>
      <Field name="description" label={t('projects.fields.description')} error={errors.description}>
        {(a11y) => (
          <textarea
            {...a11y}
            className="input"
            rows={5}
            maxLength={5000}
            value={v.description}
            onChange={(e) => set('description', e.target.value)}
          />
        )}
      </Field>
      <Field
        name="tags"
        label={t('projects.fields.tags')}
        hint={t('projects.fields.tagsHint')}
        error={errors.tags}
      >
        {(a11y) => (
          <input
            {...a11y}
            className="input"
            value={v.tags}
            onChange={(e) => set('tags', e.target.value)}
          />
        )}
      </Field>
      <Field
        name="customer_id"
        label={t('projects.fields.customer')}
        hint={t('projects.fields.customerHint')}
        error={errors.customer_id}
      >
        {(a11y) => (
          <input
            {...a11y}
            className="input"
            spellCheck={false}
            value={v.customer_id}
            onChange={(e) => set('customer_id', e.target.value)}
          />
        )}
      </Field>
      {mutation.isError && <ProblemAlert error={mutation.error} />}
      <div className="actions">
        <button type="submit" className="button button-primary" disabled={mutation.isPending}>
          {project ? t('common.save') : t('projects.createSubmit')}
        </button>
      </div>
    </form>
  );
}
