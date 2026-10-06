import { useMutation } from '@tanstack/react-query';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createMyApiKey } from '../../api/authz';
import type { CreatedApiKey, Grant } from '../../api/authzTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { Field } from '../../components/Field';
import { PATTERNS, serverFieldErrors } from '../../lib/forms';
import { GrantsEditor } from '../authz/GrantsEditor';
import { usePermissionCatalogue } from '../authz/queries';
import { useSites } from '../members/queries';

/** Parses one CIDR per line; returns the list or the validation code. */
export function parseCidrs(text: string): { cidrs: string[]; error?: string } {
  const cidrs = text
    .split(/[\n,]/)
    .map((s) => s.trim())
    .filter(Boolean);
  if (cidrs.length > 50) return { cidrs, error: 'max' };
  if (cidrs.some((c) => !PATTERNS.cidr.test(c))) return { cidrs, error: 'invalid_cidr' };
  return { cidrs };
}

export interface ApiKeyFormProps {
  onCreated: (key: CreatedApiKey) => void;
  onCancel: () => void;
}

/** Key creation: name, expiry, CIDR allow-list and scopes limited to the caller's permissions. */
export function ApiKeyForm({ onCreated, onCancel }: ApiKeyFormProps) {
  const { t } = useTranslation();
  const { can } = useSession();
  const catalogue = usePermissionCatalogue();
  const sites = useSites();
  const [name, setName] = useState('');
  const [expires, setExpires] = useState('');
  const [cidrText, setCidrText] = useState('');
  const [grants, setGrants] = useState<Grant[]>([]);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const mutation = useMutation({
    mutationFn: createMyApiKey,
    onSuccess: onCreated,
    onError: (err) => {
      const fields = serverFieldErrors(err);
      // The server reports an expiry that is not in the future as `past`.
      setErrors(fields.expires_at === 'past' ? { ...fields, expires_at: 'future' } : fields);
    },
  });

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    const found: Record<string, string> = {};
    if (!name.trim()) found.name = 'required';
    else if (name.trim().length > 100) found.name = 'max';
    const expiresAt = expires ? new Date(`${expires}T23:59:59`) : undefined;
    if (expiresAt && expiresAt.getTime() <= Date.now()) found.expires_at = 'future';
    const { cidrs, error } = parseCidrs(cidrText);
    if (error) found.allowed_cidrs = error;
    setErrors(found);
    if (Object.keys(found).length > 0) return;
    mutation.mutate({
      name: name.trim(),
      grants,
      allowed_cidrs: cidrs.length ? cidrs : undefined,
      expires_at: expiresAt?.toISOString(),
    });
  }

  return (
    <form className="section" noValidate onSubmit={onSubmit} aria-labelledby="key-form-title">
      <h3 id="key-form-title">{t('apiKeys.create')}</h3>
      <div className="form-grid">
        <Field name="name" label={t('apiKeys.name')} error={errors.name} required>
          {(a11y) => (
            <input
              {...a11y}
              className="input"
              maxLength={100}
              required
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
            rows={3}
            spellCheck={false}
            value={cidrText}
            onChange={(e) => setCidrText(e.target.value)}
          />
        )}
      </Field>
      <fieldset>
        <legend>{t('apiKeys.scopes')}</legend>
        <p className="muted hint">{t('apiKeys.scopesHint')}</p>
        <QueryState query={catalogue}>
          {(perms) => (
            <GrantsEditor
              value={grants}
              onChange={setGrants}
              permissions={perms.filter((p) => can(p.name))}
              sites={sites.data ?? []}
              errors={errors}
            />
          )}
        </QueryState>
      </fieldset>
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
