import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import type { CreatedApiKey } from '../../api/authzTypes';
import {
  createProjectApiKey,
  listProjectApiKeys,
  revokeProjectApiKey,
  rotateProjectApiKey,
} from '../../api/projectAccess';
import type { Project } from '../../api/projectTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { ConfirmAction } from '../../components/ConfirmAction';
import { Field } from '../../components/Field';
import { Pagination } from '../../components/Pagination';
import { SecretReveal } from '../../components/SecretReveal';
import { serverFieldErrors } from '../../lib/forms';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { ApiKeyTable } from '../authz/ApiKeyTable';
import { parseCidrs } from '../profile/ApiKeyForm';
import { ProjectPermissions, projectGrants } from './ProjectPermissions';
import { projectKeys } from './queries';

/** Project-owned API keys: creation (project permissions only), rotation and revocation. */
export function ApiKeysTab({ project }: { project: Project }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const pager = useCursorPagination(project.id);
  const [creating, setCreating] = useState(false);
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
  return (
    <section aria-labelledby="project-keys-title">
      <div className="page-header">
        <h2 id="project-keys-title">{t('projects.tabs.keys')}</h2>
        {!creating && (
          <button type="button" className="button" onClick={() => setCreating(true)}>
            {t('apiKeys.create')}
          </button>
        )}
      </div>
      <p className="muted">{t('projects.keys.lead')}</p>
      {secret && (
        <div className="success" role="status">
          <p>{t('apiKeys.secretFor', { name: secret.name })}</p>
          <SecretReveal label={t('apiKeys.secret')} value={secret.key} />
          <button type="button" className="button" onClick={() => setSecret(null)}>
            {t('apiKeys.secretDone')}
          </button>
        </div>
      )}
      {creating && (
        <KeyForm
          project={project}
          onCancel={() => setCreating(false)}
          onCreated={(k) => {
            setCreating(false);
            setSecret(k);
            void refresh();
          }}
        />
      )}
      {(rotate.error ?? revoke.error) ? (
        <ProblemAlert error={rotate.error ?? revoke.error} />
      ) : null}
      <QueryState query={query}>
        {(page) => (
          <ApiKeyTable
            keys={page.items}
            actions={(k) => (
              <div className="actions">
                <ConfirmAction
                  label={t('apiKeys.rotate')}
                  message={t('apiKeys.rotateConfirm', { name: k.name })}
                  onConfirm={() => rotate.mutateAsync(k.id).catch(() => undefined)}
                />
                <ConfirmAction
                  danger
                  label={t('apiKeys.revoke')}
                  message={t('apiKeys.revokeConfirm', { name: k.name })}
                  onConfirm={() => revoke.mutateAsync(k.id).catch(() => undefined)}
                />
              </div>
            )}
          />
        )}
      </QueryState>
      {query.data && <Pagination {...pager.props(query.data.next_cursor)} />}
    </section>
  );
}

interface KeyFormProps {
  project: Project;
  onCreated: (key: CreatedApiKey) => void;
  onCancel: () => void;
}

function KeyForm({ project, onCreated, onCancel }: KeyFormProps) {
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
    onError: (err) => setErrors(serverFieldErrors(err)),
  });
  function submit(e: FormEvent) {
    e.preventDefault();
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
    <form noValidate onSubmit={submit} className="section">
      <div className="form-grid">
        <Field name="name" label={t('apiKeys.name')} error={errors.name} required>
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
        <Field
          name="expires_at"
          label={t('apiKeys.expiresAt')}
          hint={t('apiKeys.expiresHint')}
          error={errors.expires_at}
        >
          {(a11y) => (
            <input
              {...a11y}
              className="input"
              type="date"
              value={expires}
              onChange={(e) => setExpires(e.target.value)}
            />
          )}
        </Field>
      </div>
      <Field
        name="allowed_cidrs"
        label={t('apiKeys.cidrs')}
        hint={t('apiKeys.cidrsHint')}
        error={errors.allowed_cidrs}
      >
        {(a11y) => (
          <textarea
            {...a11y}
            className="input"
            rows={2}
            spellCheck={false}
            value={cidrText}
            onChange={(e) => setCidrText(e.target.value)}
          />
        )}
      </Field>
      <ProjectPermissions
        project={project}
        value={perms}
        onChange={setPerms}
        legend={t('apiKeys.scopes')}
      />
      {mutation.isError && <ProblemAlert error={mutation.error} />}
      <div className="actions">
        <button type="submit" className="button button-primary" disabled={mutation.isPending}>
          {t('apiKeys.createSubmit')}
        </button>
        <button type="button" className="button" onClick={onCancel}>
          {t('confirm.cancel')}
        </button>
      </div>
    </form>
  );
}
