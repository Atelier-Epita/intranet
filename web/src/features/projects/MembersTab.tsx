import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createProjectRole, listProjectRoles } from '../../api/projectAccess';
import type { Project } from '../../api/projectTypes';
import { QueryState } from '../../app/QueryState';
import { EmptyState } from '../../components/EmptyState';
import { FormModal } from '../../components/form/FormModal';
import { TextInput } from '../../components/form/fields';
import { useFormSave } from '../../components/form/useFormSave';
import { Pagination } from '../../components/Pagination';
import { SectionHeader } from '../../components/SectionHeader';
import { StatusBadge } from '../../components/StatusBadge';
import { usePagedList } from '../../lib/usePagedList';
import { MemberName } from './MemberName';
import { useSubForm } from './overlays';
import { ProjectPermissions, projectGrants } from './ProjectPermissions';
import { ProjectRoleCard } from './ProjectRoleCard';
import { projectKeys } from './queries';

/** Project members and project roles (authz project endpoints). */
export function MembersTab({ project }: { project: Project }) {
  const { t } = useTranslation();
  const form = useSubForm('project-role');
  const { query, pagination } = usePagedList(
    projectKeys.roles(project.id),
    {},
    (page, signal) => listProjectRoles(project, page, signal),
    { limit: null },
  );
  return (
    <section aria-labelledby="project-members-title" className="flex flex-col gap-6">
      <div>
        <h3 id="project-members-title" className="mb-3 font-semibold text-md text-primary">
          {t('projects.members.title')}
        </h3>
        <ul aria-label={t('projects.fields.members')} className="flex flex-wrap gap-2">
          {project.member_ids.map((id) => (
            <li key={id}>
              <StatusBadge dot={false} tone={id === project.owner_id ? 'brand' : 'gray'} size="md">
                <MemberName id={id} erased={project.owner_erased && id === project.owner_id} />
                {id === project.owner_id && ` · ${t('projects.fields.owner')}`}
              </StatusBadge>
            </li>
          ))}
        </ul>
        <p className="mt-2 text-sm text-tertiary">{t('projects.members.syncHint')}</p>
      </div>
      <div>
        <SectionHeader
          title={t('projects.members.roles')}
          titleId="project-roles-title"
          addLabel={t('projects.members.createRole')}
          onAdd={() => form.open({ sub: 'new' })}
        />
        <QueryState query={query}>
          {(page) =>
            page.items.length === 0 ? (
              <EmptyState compact title={t('projects.members.noRoles')} />
            ) : (
              <div className="flex flex-col gap-3">
                {page.items.map((role) => (
                  <ProjectRoleCard key={role.id} project={project} role={role} />
                ))}
                <Pagination {...pagination} />
              </div>
            )
          }
        </QueryState>
      </div>
      {form.isOpen && <RoleCreateModal project={project} onClose={form.close} />}
    </section>
  );
}

function RoleCreateModal({ project, onClose }: { project: Project; onClose: () => void }) {
  const { t } = useTranslation();
  const [name, setName] = useState('');
  const [description, setDescription] = useState('');
  const [perms, setPerms] = useState<string[]>([]);
  const { errors, modal } = useFormSave({
    validate: () => ({
      input: {
        name: name.trim(),
        description: description.trim() || undefined,
        grants: projectGrants(project, perms),
      },
      errors: { name: name.trim() ? undefined : 'required' },
    }),
    save: (input) => createProjectRole(project, input),
    invalidate: [projectKeys.roles(project.id)],
    success: t('projects.members.roleCreated'),
    onSaved: onClose,
  });

  return (
    <FormModal
      onClose={onClose}
      title={t('projects.members.createRole')}
      size="lg"
      {...modal}
      submitLabel={t('projects.members.createRole')}
    >
      <TextInput
        label={t('projects.members.roleName')}
        value={name}
        onChange={setName}
        maxLength={100}
        error={errors.name}
        isRequired
      />
      <TextInput
        label={t('projects.fields.description')}
        value={description}
        onChange={setDescription}
        maxLength={1000}
        error={errors.description}
      />
      <ProjectPermissions
        project={project}
        value={perms}
        onChange={setPerms}
        legend={t('projects.members.permissions')}
      />
    </FormModal>
  );
}
