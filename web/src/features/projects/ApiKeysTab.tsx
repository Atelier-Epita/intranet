import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import type { ApiKey } from '../../api/authzTypes';
import {
  createProjectApiKey,
  listProjectApiKeys,
  revokeProjectApiKey,
  rotateProjectApiKey,
} from '../../api/projectAccess';
import type { Project } from '../../api/projectTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { SectionHeader } from '../../components/SectionHeader';
import { StatusBadge } from '../../components/StatusBadge';
import { formatDateTime } from '../../lib/dates';
import { usePagedList } from '../../lib/usePagedList';
import { ApiKeyFormModal, type ApiKeyFormModalProps } from '../authz/ApiKeyForm';
import { keyState } from '../authz/apiKeys';
import { useApiKeyActions } from '../authz/useApiKeyActions';
import { useSubForm } from './overlays';
import { ProjectPermissions, projectGrants } from './ProjectPermissions';
import { projectKeys } from './queries';

/** Project-owned API keys: creation (project permissions only), rotation and revocation. */
export function ApiKeysTab({ project }: { project: Project }) {
  const { t, i18n } = useTranslation();
  const form = useSubForm('project-key');
  const queryKey = projectKeys.keys(project.id);
  const list = usePagedList(queryKey, {}, (p, signal) => listProjectApiKeys(project, p, signal), {
    limit: null,
  });
  const keys = useApiKeyActions({
    rotate: (id) => rotateProjectApiKey(project, id),
    revoke: (id) => revokeProjectApiKey(project, id),
    queryKey,
    quiet: true,
  });
  const date = (iso?: string) => (iso ? formatDateTime(iso, i18n.language) : undefined);

  const columns: Column<ApiKey>[] = [
    { id: 'name', header: t('apiKeys.name'), isRowHeader: true, cell: (k) => k.name },
    { id: 'prefix', header: t('apiKeys.prefix'), cell: (k) => <code>atl_{k.prefix}_…</code> },
    {
      id: 'scopes',
      header: t('apiKeys.scopes'),
      hideBelow: 'md',
      cell: (k) =>
        (k.grants ?? []).length === 0 ? (
          t('apiKeys.noScope')
        ) : (
          <span className="whitespace-normal break-all font-mono text-xs">
            {(k.grants ?? []).map((g) => g.permission).join(', ')}
          </span>
        ),
    },
    {
      id: 'cidrs',
      header: t('apiKeys.cidrs'),
      hideBelow: 'lg',
      cell: (k) => (k.allowed_cidrs ?? []).join(', ') || t('apiKeys.anyIp'),
    },
    {
      id: 'expires',
      header: t('apiKeys.expiresAt'),
      hideBelow: 'sm',
      cell: (k) => date(k.expires_at) ?? t('apiKeys.never'),
    },
    {
      id: 'used',
      header: t('apiKeys.lastUsed'),
      hideBelow: 'lg',
      cell: (k) => date(k.last_used_at) ?? '—',
    },
    {
      id: 'state',
      header: t('apiKeys.state'),
      cell: (k) => {
        const state = keyState(k);
        return (
          <StatusBadge tone={state === 'active' ? 'success' : 'error'}>
            {t(`apiKeys.states.${state}`)}
          </StatusBadge>
        );
      },
    },
  ];

  return (
    <section aria-labelledby="project-keys-title" className="flex flex-col gap-3">
      <SectionHeader
        title={t('projects.tabs.keys')}
        titleId="project-keys-title"
        addLabel={t('apiKeys.create')}
        onAdd={() => form.open({ sub: 'new' })}
      />
      <p className="text-sm text-tertiary">{t('projects.keys.lead')}</p>
      {keys.error && <ProblemAlert error={keys.error} />}
      <DataTable
        {...list}
        label={t('projects.tabs.keys')}
        columns={columns}
        getRowId={(k) => k.id}
        empty={<EmptyState compact title={t('apiKeys.empty')} />}
        rowActions={keys.rowActions}
      />
      {form.isOpen && (
        <KeyFormModal
          project={project}
          onClose={form.close}
          onCreated={(key) => {
            form.close();
            keys.reveal(key);
          }}
        />
      )}
      {keys.secretModal}
    </section>
  );
}

function KeyFormModal({
  project,
  ...props
}: { project: Project } & Pick<ApiKeyFormModalProps, 'onCreated' | 'onClose'>) {
  const { t } = useTranslation();
  const [perms, setPerms] = useState<string[]>([]);
  return (
    <ApiKeyFormModal
      {...props}
      grants={projectGrants(project, perms)}
      create={(input) => createProjectApiKey(project, input)}
    >
      {() => (
        <ProjectPermissions
          project={project}
          value={perms}
          onChange={setPerms}
          legend={t('apiKeys.scopes')}
        />
      )}
    </ApiKeyFormModal>
  );
}
