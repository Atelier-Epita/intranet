import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Edit01, Trash01 } from '@untitledui/icons';
import type { ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import { changeProjectStatus, deleteProject, provisionProject } from '../../api/projects';
import type { Project, ProjectStatus } from '../../api/projectTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useConfirm } from '../../components/overlay/ConfirmDialog';
import { StatusBadge } from '../../components/StatusBadge';
import { toast } from '../../components/toast';
import { formatDateTime } from '../../lib/dates';
import { ResourceLink } from '../hovercard/HoverCard';
import { useSites } from '../members/queries';
import { MemberName } from './MemberName';
import { useProjectEditModal } from './overlays';
import { capable, nextStatuses, projectKeys } from './queries';

function Row({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="grid gap-1 py-3 sm:grid-cols-[11rem_minmax(0,1fr)] sm:gap-4">
      <dt className="font-medium text-sm text-tertiary">{label}</dt>
      <dd className="min-w-0 break-words text-primary text-sm">{children}</dd>
    </div>
  );
}

/** Details, status transitions, roles provisioning, edition and deletion of a project. */
export function OverviewTab({ project, onDeleted }: { project: Project; onDeleted: () => void }) {
  const { t, i18n } = useTranslation();
  const lang = i18n.language;
  const sites = useSites();
  const site = sites.data?.find((s) => s.id === project.site_id)?.name ?? project.site_id;
  return (
    <div className="flex flex-col gap-6">
      {project.description && (
        <p className="whitespace-pre-wrap text-secondary text-sm">{project.description}</p>
      )}
      <Provisioning project={project} />
      <dl className="divide-y divide-secondary">
        <Row label={t('projects.fields.site')}>{site}</Row>
        <Row label={t('projects.fields.owner')}>
          <MemberName id={project.owner_id} erased={project.owner_erased} />
        </Row>
        <Row label={t('projects.fields.members')}>
          {t('projects.membersCount', { count: project.member_ids.length })}
        </Row>
        {project.tags.length > 0 && (
          <Row label={t('projects.fields.tags')}>
            <span className="flex flex-wrap gap-1.5">
              {project.tags.map((tag) => (
                <StatusBadge key={tag} dot={false}>
                  {tag}
                </StatusBadge>
              ))}
            </span>
          </Row>
        )}
        {project.customer_id && (
          <Row label={t('projects.fields.customer')}>
            <ResourceLink kind="customer" id={project.customer_id} />
          </Row>
        )}
        <Row label={t('projects.fields.createdAt')}>{formatDateTime(project.created_at, lang)}</Row>
        {project.status_changed_at && (
          <Row label={t('projects.fields.statusChangedAt')}>
            {formatDateTime(project.status_changed_at, lang)}
          </Row>
        )}
      </dl>
      <StatusActions project={project} />
      <Admin project={project} onDeleted={onDeleted} />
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
    <div
      role="status"
      className="flex flex-col gap-3 rounded-xl bg-warning-primary p-4 text-sm text-warning-primary ring-1 ring-warning-secondary"
    >
      <p>{t('projects.provisioning.pending')}</p>
      {capable(project, 'update') && (
        <div>
          <Button
            color="secondary"
            size="sm"
            isLoading={retry.isPending}
            onPress={() => retry.mutate()}
          >
            {t('projects.provisioning.retry')}
          </Button>
        </div>
      )}
      {retry.isError && <ProblemAlert error={retry.error} />}
    </div>
  );
}

function StatusActions({ project }: { project: Project }) {
  const { t } = useTranslation();
  const confirm = useConfirm();
  const save = useSaveProject(project.id);
  const change = useMutation({
    mutationFn: (status: ProjectStatus) => changeProjectStatus(project.id, status),
    onSuccess: (next) => {
      save(next);
      toast.success(t('projects.statusChanged', { status: t(`projects.statuses.${next.status}`) }));
    },
  });
  const next = nextStatuses(project.status);
  if (!capable(project, 'update') || next.length === 0) return null;

  async function cancel() {
    const ok = await confirm({
      title: t('projects.transitions.cancelled'),
      description: t('projects.cancelConfirm'),
      confirmLabel: t('projects.transitions.cancelled'),
      destructive: true,
    });
    if (ok) change.mutate('cancelled');
  }

  return (
    <section aria-labelledby="project-status-title" className="flex flex-col gap-3">
      <h3 id="project-status-title" className="font-semibold text-md text-primary">
        {t('projects.statusTitle')}
      </h3>
      <div className="flex flex-wrap gap-2">
        {next.map((s) =>
          s === 'cancelled' ? (
            <Button
              key={s}
              color="secondary-destructive"
              size="sm"
              isDisabled={change.isPending}
              onPress={cancel}
            >
              {t('projects.transitions.cancelled')}
            </Button>
          ) : (
            <Button
              key={s}
              color="secondary"
              size="sm"
              isDisabled={change.isPending}
              onPress={() => change.mutate(s)}
            >
              {t(`projects.transitions.${s}`)}
            </Button>
          ),
        )}
      </div>
      {change.isError && <ProblemAlert error={change.error} />}
    </section>
  );
}

function Admin({ project, onDeleted }: { project: Project; onDeleted: () => void }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const confirm = useConfirm();
  const edit = useProjectEditModal();
  const remove = useMutation({
    mutationFn: () => deleteProject(project.id),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: projectKeys.lists() });
      client.removeQueries({ queryKey: projectKeys.detail(project.id) });
      toast.success(t('projects.deleted', { name: project.name }));
      onDeleted();
    },
  });
  if (!capable(project, 'update') && !capable(project, 'delete')) return null;

  async function onDelete() {
    const ok = await confirm({
      title: t('projects.deleteTitle'),
      description: t('projects.deleteConfirm', { name: project.name }),
      confirmLabel: t('common.delete'),
      destructive: true,
      typeToConfirm: project.name,
    });
    if (ok) remove.mutate();
  }

  return (
    <div className="flex flex-col gap-3 border-secondary border-t pt-4">
      <div className="flex flex-wrap gap-3">
        {capable(project, 'update') && (
          <Button
            color="secondary"
            size="md"
            iconLeading={Edit01}
            onPress={() => edit.open({ project: project.id })}
          >
            {t('common.edit')}
          </Button>
        )}
        {capable(project, 'delete') && (
          <Button
            color="secondary-destructive"
            size="md"
            iconLeading={Trash01}
            isLoading={remove.isPending}
            onPress={onDelete}
          >
            {t('common.delete')}
          </Button>
        )}
      </div>
      {remove.isError && <ProblemAlert error={remove.error} />}
    </div>
  );
}
