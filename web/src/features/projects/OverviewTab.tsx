import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Link, useNavigate } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import { changeProjectStatus, deleteProject, provisionProject } from '../../api/projects';
import type { Project, ProjectStatus } from '../../api/projectTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { ConfirmAction } from '../../components/ConfirmAction';
import { formatDateTime } from '../../lib/dates';
import { useSites } from '../members/queries';
import { MemberName } from './MemberName';
import { capable, nextStatuses, projectKeys } from './queries';

/** Details, status transitions, roles provisioning and deletion of a project. */
export function OverviewTab({ project }: { project: Project }) {
  const { t, i18n } = useTranslation();
  const lang = i18n.language;
  const sites = useSites();
  const site = sites.data?.find((s) => s.id === project.site_id)?.name ?? project.site_id;
  return (
    <div>
      {project.description && <p style={{ whiteSpace: 'pre-wrap' }}>{project.description}</p>}
      <dl className="dl">
        <div className="dl-row">
          <dt>{t('projects.fields.site')}</dt>
          <dd>{site}</dd>
        </div>
        <div className="dl-row">
          <dt>{t('projects.fields.owner')}</dt>
          <dd>
            <MemberName id={project.owner_id} erased={project.owner_erased} />
          </dd>
        </div>
        <div className="dl-row">
          <dt>{t('projects.fields.members')}</dt>
          <dd>{t('projects.membersCount', { count: project.member_ids.length })}</dd>
        </div>
        {project.tags.length > 0 && (
          <div className="dl-row">
            <dt>{t('projects.fields.tags')}</dt>
            <dd>
              {project.tags.map((tag) => (
                <span key={tag} className="badge">
                  {tag}
                </span>
              ))}
            </dd>
          </div>
        )}
        {project.customer_id && (
          <div className="dl-row">
            <dt>{t('projects.fields.customer')}</dt>
            <dd>
              <code>{project.customer_id}</code>
            </dd>
          </div>
        )}
        <div className="dl-row">
          <dt>{t('projects.fields.createdAt')}</dt>
          <dd>{formatDateTime(project.created_at, lang)}</dd>
        </div>
        {project.status_changed_at && (
          <div className="dl-row">
            <dt>{t('projects.fields.statusChangedAt')}</dt>
            <dd>{formatDateTime(project.status_changed_at, lang)}</dd>
          </div>
        )}
      </dl>
      <Provisioning project={project} />
      <StatusActions project={project} />
      <Admin project={project} />
    </div>
  );
}

function useSaveProject(id: string) {
  const client = useQueryClient();
  return (next: Project) => {
    client.setQueryData(projectKeys.detail(id), next);
    void client.invalidateQueries({ queryKey: projectKeys.lists() });
  };
}

function Provisioning({ project }: { project: Project }) {
  const { t } = useTranslation();
  const save = useSaveProject(project.id);
  const retry = useMutation({ mutationFn: () => provisionProject(project.id), onSuccess: save });
  if (project.roles.state !== 'pending') return null;
  return (
    <div className="alert" role="status">
      <p>{t('projects.provisioning.pending')}</p>
      {capable(project, 'update') && (
        <button
          type="button"
          className="button"
          disabled={retry.isPending}
          onClick={() => retry.mutate()}
        >
          {t('projects.provisioning.retry')}
        </button>
      )}
      {retry.isError && <ProblemAlert error={retry.error} />}
    </div>
  );
}

function StatusActions({ project }: { project: Project }) {
  const { t } = useTranslation();
  const save = useSaveProject(project.id);
  const change = useMutation({
    mutationFn: (status: ProjectStatus) => changeProjectStatus(project.id, status),
    onSuccess: save,
  });
  const next = nextStatuses(project.status);
  if (!capable(project, 'update') || next.length === 0) return null;
  return (
    <section className="section" aria-labelledby="project-status-title">
      <h2 id="project-status-title">{t('projects.statusTitle')}</h2>
      <div className="actions">
        {next.map((s) =>
          s === 'cancelled' ? (
            <ConfirmAction
              key={s}
              danger
              label={t('projects.transitions.cancelled')}
              message={t('projects.cancelConfirm')}
              onConfirm={() => change.mutateAsync(s)}
            />
          ) : (
            <button
              key={s}
              type="button"
              className="button"
              disabled={change.isPending}
              onClick={() => change.mutate(s)}
            >
              {t(`projects.transitions.${s}`)}
            </button>
          ),
        )}
      </div>
      {change.isError && <ProblemAlert error={change.error} />}
    </section>
  );
}

function Admin({ project }: { project: Project }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const navigate = useNavigate();
  const remove = useMutation({
    mutationFn: () => deleteProject(project.id),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: projectKeys.lists() });
      void navigate({ to: '/app/projects' });
    },
  });
  if (!capable(project, 'update') && !capable(project, 'delete')) return null;
  return (
    <div className="actions section">
      {capable(project, 'update') && (
        <Link
          to="/app/projects/$projectId/edit"
          params={{ projectId: project.id }}
          className="button"
        >
          {t('common.edit')}
        </Link>
      )}
      {capable(project, 'delete') && (
        <ConfirmAction
          danger
          label={t('common.delete')}
          message={t('projects.deleteConfirm', { name: project.name })}
          confirmText={project.name}
          onConfirm={() => remove.mutateAsync()}
        />
      )}
      {remove.isError && <ProblemAlert error={remove.error} />}
    </div>
  );
}
