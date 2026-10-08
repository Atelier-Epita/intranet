import { useMutation, useQuery } from '@tanstack/react-query';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createWebhook, getPreferences } from '../../api/notifications';
import type { Webhook, WebhookKind, WebhookScope } from '../../api/notificationTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { Field } from '../../components/Field';
import { serverFieldErrors } from '../../lib/forms';
import { notificationKeys, typeLabelKey } from './queries';

export interface WebhookFormProps {
  scope: WebhookScope;
  onCreated: (w: Webhook) => void;
  onCancel: () => void;
}

/** Validates a webhook URL for its kind; returns an error code or undefined. */
export function webhookUrlError(kind: WebhookKind, url: string): string | undefined {
  if (!url.trim()) return 'required';
  let u: URL;
  try {
    u = new URL(url.trim());
  } catch {
    return 'url';
  }
  if (u.protocol !== 'https:') return 'url';
  if (kind === 'discord' && !/^(\w+\.)?discord(app)?\.com$/.test(u.hostname)) return 'url';
  return undefined;
}

/** Creation of a personal or organisation webhook. */
export function WebhookForm({ scope, onCreated, onCancel }: WebhookFormProps) {
  const { t } = useTranslation();
  const [kind, setKind] = useState<WebhookKind>('discord');
  const [name, setName] = useState('');
  const [url, setUrl] = useState('');
  const [locale, setLocale] = useState('fr');
  const [types, setTypes] = useState<string[]>([]);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const prefs = useQuery({
    queryKey: notificationKeys.prefs,
    queryFn: ({ signal }) => getPreferences(signal),
    enabled: scope === 'organization',
  });
  const orgTypes = (prefs.data?.types ?? []).filter((p) => p.organization).map((p) => p.type);
  const mutation = useMutation({
    mutationFn: createWebhook,
    onSuccess: onCreated,
    onError: (err) => setErrors(serverFieldErrors(err)),
  });

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    const found: Record<string, string> = {};
    if (!name.trim()) found.name = 'required';
    const urlError = webhookUrlError(kind, url);
    if (urlError) found.url = urlError;
    setErrors(found);
    if (Object.keys(found).length > 0) return;
    mutation.mutate({
      scope,
      kind,
      name: name.trim(),
      url: url.trim(),
      locale,
      types: scope === 'organization' ? types : undefined,
    });
  }

  return (
    <form
      className="section"
      noValidate
      onSubmit={onSubmit}
      aria-labelledby={`webhook-form-${scope}`}
    >
      <h3 id={`webhook-form-${scope}`}>{t('notifications.webhooks.create')}</h3>
      <div className="form-grid">
        <Field name="kind" label={t('notifications.webhooks.kind')}>
          {(a11y) => (
            <select
              {...a11y}
              className="input"
              value={kind}
              onChange={(e) => setKind(e.target.value as WebhookKind)}
            >
              <option value="discord">{t('notifications.webhooks.kinds.discord')}</option>
              <option value="webhook">{t('notifications.webhooks.kinds.webhook')}</option>
            </select>
          )}
        </Field>
        <Field name="name" label={t('notifications.webhooks.name')} error={errors.name} required>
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
          name="url"
          label={t('notifications.webhooks.url')}
          hint={t('notifications.webhooks.urlHint')}
          error={errors.url}
          required
        >
          {(a11y) => (
            <input
              {...a11y}
              className="input"
              type="url"
              maxLength={2048}
              value={url}
              onChange={(e) => setUrl(e.target.value)}
            />
          )}
        </Field>
        <Field name="locale" label={t('notifications.webhooks.locale')}>
          {(a11y) => (
            <select
              {...a11y}
              className="input"
              value={locale}
              onChange={(e) => setLocale(e.target.value)}
            >
              <option value="fr">{t('prefs.fr')}</option>
              <option value="en">{t('prefs.en')}</option>
            </select>
          )}
        </Field>
      </div>
      {scope === 'organization' && (
        <fieldset className="checks">
          <legend>{t('notifications.webhooks.types')}</legend>
          <p className="hint">{t('notifications.webhooks.typesHint')}</p>
          {orgTypes.map((type) => (
            <label key={type} className="choice">
              <input
                type="checkbox"
                checked={types.includes(type)}
                onChange={(e) =>
                  setTypes((ts) =>
                    e.target.checked ? [...ts, type] : ts.filter((x) => x !== type),
                  )
                }
              />{' '}
              {t(typeLabelKey(type), { defaultValue: type })}
            </label>
          ))}
        </fieldset>
      )}
      {kind === 'webhook' && <p className="hint">{t('notifications.webhooks.signature')}</p>}
      {mutation.error && Object.keys(errors).length === 0 ? (
        <ProblemAlert error={mutation.error} />
      ) : null}
      <div className="actions">
        <button type="submit" className="button button-primary" disabled={mutation.isPending}>
          {t('notifications.webhooks.submit')}
        </button>
        <button type="button" className="button" onClick={onCancel}>
          {t('notifications.webhooks.cancel')}
        </button>
      </div>
    </form>
  );
}
