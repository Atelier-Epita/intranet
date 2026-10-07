import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createProjectRole, listProjectRoles } from '../../api/projectAccess';
import type { Project } from '../../api/projectTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { Field } from '../../components/Field';
import { Pagination } from '../../components/Pagination';
import { serverFieldErrors } from '../../lib/forms';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { MemberName } from './MemberName';
import { ProjectPermissions, projectGrants } from './ProjectPermissions';
import { ProjectRoleCard } from './ProjectRoleCard';
import { projectKeys } from './queries';

/** Project members and project roles (authz project endpoints). */
export function MembersTab({ project }: { project: Project }) {
  const { t } = useTranslation();
  const pager = useCursorPagination(project.id);
  const [creating, setCreating] = useState(false);
  const query = useQuery({
    queryKey: [...projectKeys.roles(project.id), pager.cursor],
    queryFn: ({ signal }) => listProjectRoles(project, { cursor: pager.cursor }, signal),
    placeholderData: keepPreviousData,
  });
  return (
    <section aria-labelledby="project-members-title">
      <h2 id="project-members-title">{t('projects.members.title')}</h2>
      <ul className="list-plain" aria-label={t('projects.fields.members')}>
        {project.member_ids.map((id) => (
          <li key={id}>
            <MemberName id={id} erased={project.owner_erased && id === project.owner_id} />
            {id === project.owner_id && <span className="badge">{t('projects.fields.owner')}</span>}
          </li>
        ))}
      </ul>
      <p className="muted hint">{t('projects.members.syncHint')}</p>
      <div className="page-header">
        <h3>{t('projects.members.roles')}</h3>
        {!creating && (
          <button type="button" className="button" onClick={() => setCreating(true)}>
            {t('projects.members.createRole')}
          </button>
        )}
      </div>
      {creating && <RoleCreateForm project={project} onDone={() => setCreating(false)} />}
      <QueryState query={query}>
        {(page) =>
          page.items.length === 0 ? (
            <p className="muted">{t('projects.members.noRoles')}</p>
          ) : (
            <>
              {page.items.map((role) => (
                <ProjectRoleCard key={role.id} project={project} role={role} />
              ))}
              <Pagination {...pager.props(page.next_cursor)} />
            </>
          )
        }
      </QueryState>
    </section>
  );
}

function RoleCreateForm({ project, onDone }: { project: Project; onDone: () => void }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const [name, setName] = useState('');
  const [description, setDescription] = useState('');
  const [perms, setPerms] = useState<string[]>([]);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const mutation = useMutation({
    mutationFn: () =>
      createProjectRole(project, {
        name: name.trim(),
        description: description.trim() || undefined,
        grants: projectGrants(project, perms),
      }),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: projectKeys.roles(project.id) });
      onDone();
    },
    onError: (err) => setErrors(serverFieldErrors(err)),
  });
  function submit(e: FormEvent) {
    e.preventDefault();
    if (!name.trim()) return setErrors({ name: 'required' });
    setErrors({});
    mutation.mutate();
  }
  return (
    <form noValidate onSubmit={submit} className="section">
      <Field name="name" label={t('projects.members.roleName')} error={errors.name} required>
        {(a11y) => (
          <input
            {...a11y}
            className="input"
            maxLength={100}
            value={name}
            onChange={(e) => setName(e.target.value)}
          />
        )}
      </Field>
      <Field name="description" label={t('projects.fields.description')} error={errors.description}>
        {(a11y) => (
          <input
            {...a11y}
            className="input"
            maxLength={1000}
            value={description}
            onChange={(e) => setDescription(e.target.value)}
          />
        )}
      </Field>
      <ProjectPermissions
        project={project}
        value={perms}
        onChange={setPerms}
        legend={t('projects.members.permissions')}
      />
      {mutation.isError && <ProblemAlert error={mutation.error} />}
      <div className="actions">
        <button type="submit" className="button button-primary" disabled={mutation.isPending}>
          {t('projects.members.createRole')}
        </button>
        <button type="button" className="button" onClick={onDone}>
          {t('confirm.cancel')}
        </button>
      </div>
    </form>
  );
}
