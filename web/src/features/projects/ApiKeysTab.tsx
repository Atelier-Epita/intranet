import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import type { ApiKey, CreatedApiKey } from '../../api/authzTypes';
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
import { DateField } from '../../components/form/DateField';
import { mergeFieldErrors } from '../../components/form/errors';
import { FormModal } from '../../components/form/FormModal';
import { TextAreaField, TextInput } from '../../components/form/fields';
import { AppModal } from '../../components/overlay/AppModal';
import { useConfirm } from '../../components/overlay/ConfirmDialog';
import { SecretReveal } from '../../components/SecretReveal';
import { StatusBadge } from '../../components/StatusBadge';
import { formatDateTime } from '../../lib/dates';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { keyState } from '../authz/ApiKeyTable';
import { parseCidrs } from '../profile/ApiKeyForm';
import { useSubForm } from './overlays';
import { ProjectPermissions, projectGrants } from './ProjectPermissions';
import { projectKeys } from './queries';
import { SectionHeader } from './SubFormModal';

/** Project-owned API keys: creation (project permissions only), rotation and revocation. */
export function ApiKeysTab({ project }: { project: Project }) {
  const { t, i18n } = useTranslation();
  const client = useQueryClient();
  const confirm = useConfirm();
  const form = useSubForm('project-key');
  const pager = useCursorPagination(project.id);
  const [secret, setSecret] = useState<CreatedApiKey | null>(null);
  const key = projectKeys.keys(project.id);
  const query = useQuery({
    queryKey: [...key, pager.cursor],
    queryFn: ({ signal }) => listProjectApiKeys(project, { cursor: pager.cursor }, signal),
    placeholderData: keepPreviousData,
  });
  const refresh = () => client.invalidateQueries({ queryKey: key });
  const rotate = useMutation({
    mutationFn: (id: string) => rotateProjectApiKey(project, id),
    onSuccess: (k) => {
      setSecret(k);
      void refresh();
    },
  });
  const revoke = useMutation({
    mutationFn: (id: string) => revokeProjectApiKey(project, id),
    onSuccess: refresh,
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

  async function onRotate(k: ApiKey) {
    const ok = await confirm({
      title: t('apiKeys.rotate'),
      description: t('apiKeys.rotateConfirm', { name: k.name }),
    });
    if (ok) rotate.mutate(k.id);
  }

  async function onRevoke(k: ApiKey) {
    const ok = await confirm({
      title: t('apiKeys.revoke'),
      description: t('apiKeys.revokeConfirm', { name: k.name }),
      confirmLabel: t('apiKeys.revoke'),
      destructive: true,
    });
    if (ok) revoke.mutate(k.id);
  }

  return (
    <section aria-labelledby="project-keys-title" className="flex flex-col gap-3">
      <SectionHeader
        title={t('projects.tabs.keys')}
        titleId="project-keys-title"
        addLabel={t('apiKeys.create')}
        onAdd={() => form.open({ sub: 'new' })}
      />
      <p className="text-sm text-tertiary">{t('projects.keys.lead')}</p>
      {(rotate.error ?? revoke.error) ? (
        <ProblemAlert error={rotate.error ?? revoke.error} />
      ) : null}
      <DataTable
        label={t('projects.tabs.keys')}
        columns={columns}
        rows={query.data?.items}
        getRowId={(k) => k.id}
        isLoading={query.isPending}
        error={query.error}
        onRetry={() => query.refetch()}
        empty={<EmptyState compact title={t('apiKeys.empty')} />}
        rowActions={(k) =>
          keyState(k) === 'active'
            ? [
                { id: 'rotate', label: t('apiKeys.rotate'), onAction: () => onRotate(k) },
                {
                  id: 'revoke',
                  label: t('apiKeys.revoke'),
                  destructive: true,
                  onAction: () => onRevoke(k),
                },
              ]
            : []
        }
        pagination={pager.props(query.data?.next_cursor)}
      />
      {form.isOpen && (
        <KeyFormModal
          project={project}
          onClose={form.close}
          onCreated={(k) => {
            form.close();
            setSecret(k);
            void refresh();
          }}
        />
      )}
      <AppModal
        isOpen={secret !== null}
        onOpenChange={(open) => !open && setSecret(null)}
        title={t('apiKeys.secret')}
        description={secret?.name}
        isDismissable={false}
        footer={(close) => (
          <Button size="md" onPress={close}>
            {t('apiKeys.secretDone')}
          </Button>
        )}
      >
        {secret && <SecretReveal label={t('apiKeys.secret')} value={secret.key} />}
      </AppModal>
    </section>
  );
}

interface KeyFormModalProps {
  project: Project;
  onCreated: (key: CreatedApiKey) => void;
  onClose: () => void;
}

function KeyFormModal({ project, onCreated, onClose }: KeyFormModalProps) {
  const { t } = useTranslation();
  const [name, setName] = useState('');
  const [expires, setExpires] = useState('');
  const [cidrText, setCidrText] = useState('');
  const [perms, setPerms] = useState<string[]>([]);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const mutation = useMutation({
    mutationFn: (input: Parameters<typeof createProjectApiKey>[1]) =>
      createProjectApiKey(project, input),
    onSuccess: onCreated,
  });
  const fieldErrors = mergeFieldErrors(errors, mutation.error);

  function submit() {
    const found: Record<string, string> = {};
    if (!name.trim()) found.name = 'required';
    const expiresAt = expires ? new Date(`${expires}T23:59:59`) : undefined;
    if (expiresAt && expiresAt.getTime() <= Date.now()) found.expires_at = 'future';
    const { cidrs, error } = parseCidrs(cidrText);
    if (error) found.allowed_cidrs = error;
    setErrors(found);
    if (Object.keys(found).length > 0) return;
    mutation.mutate({
      name: name.trim(),
      grants: projectGrants(project, perms),
      allowed_cidrs: cidrs.length ? cidrs : undefined,
      expires_at: expiresAt?.toISOString(),
    });
  }

  return (
    <FormModal
      isOpen
      onOpenChange={(open) => !open && onClose()}
      title={t('apiKeys.create')}
      size="lg"
      onSubmit={submit}
      isSubmitting={mutation.isPending}
      error={mutation.error}
      submitLabel={t('apiKeys.createSubmit')}
    >
      <div className="grid gap-4 sm:grid-cols-2">
        <TextInput
          label={t('apiKeys.name')}
          value={name}
          onChange={setName}
          maxLength={100}
          error={fieldErrors.name}
          isRequired
        />
        <DateField
          label={t('apiKeys.expiresAt')}
          hint={t('apiKeys.expiresHint')}
          value={expires}
          onChange={setExpires}
          error={fieldErrors.expires_at}
        />
      </div>
      <TextAreaField
        label={t('apiKeys.cidrs')}
        hint={t('apiKeys.cidrsHint')}
        rows={2}
        value={cidrText}
        onChange={setCidrText}
        error={fieldErrors.allowed_cidrs}
      />
      <ProjectPermissions
        project={project}
        value={perms}
        onChange={setPerms}
        legend={t('apiKeys.scopes')}
      />
    </FormModal>
  );
}
