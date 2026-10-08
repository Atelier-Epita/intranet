import { useMutation, useQuery } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createWebhook, getPreferences } from '../../api/notifications';
import type { Webhook, WebhookKind, WebhookScope } from '../../api/notificationTypes';
import { CheckboxGroup } from '../../components/form/CheckboxGroup';
import { mergeFieldErrors } from '../../components/form/errors';
import { FormModal } from '../../components/form/FormModal';
import { SelectField, TextInput } from '../../components/form/fields';
import { notificationKeys, typeLabelKey } from './queries';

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

export interface WebhookFormModalProps {
  scope: WebhookScope;
  onCreated: (w: Webhook) => void;
  onClose: () => void;
}

/** Creation of a personal or organisation webhook in a modal. */
export function WebhookFormModal({ scope, onCreated, onClose }: WebhookFormModalProps) {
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
  const mutation = useMutation({ mutationFn: createWebhook, onSuccess: onCreated });
  const fieldErrors = mergeFieldErrors(errors, mutation.error);

  function submit() {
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
    <FormModal
      isOpen
      onOpenChange={(open) => !open && onClose()}
      title={t('notifications.webhooks.create')}
      size={scope === 'organization' ? 'lg' : 'md'}
      onSubmit={submit}
      isSubmitting={mutation.isPending}
      error={mutation.error}
      submitLabel={t('notifications.webhooks.submit')}
    >
      <div className="grid gap-4 sm:grid-cols-2">
        <SelectField
          label={t('notifications.webhooks.kind')}
          value={kind}
          onChange={(k) => setKind(k as WebhookKind)}
          options={(['discord', 'webhook'] as const).map((k) => ({
            id: k,
            label: t(`notifications.webhooks.kinds.${k}`),
          }))}
        />
        <TextInput
          label={t('notifications.webhooks.name')}
          value={name}
          onChange={setName}
          maxLength={100}
          error={fieldErrors.name}
          isRequired
        />
      </div>
      <TextInput
        label={t('notifications.webhooks.url')}
        hint={t('notifications.webhooks.urlHint')}
        type="url"
        value={url}
        onChange={setUrl}
        maxLength={2048}
        error={fieldErrors.url}
        isRequired
      />
      <SelectField
        label={t('notifications.webhooks.locale')}
        value={locale}
        onChange={setLocale}
        options={[
          { id: 'fr', label: t('prefs.fr') },
          { id: 'en', label: t('prefs.en') },
        ]}
      />
      {scope === 'organization' && (
        <div className="flex flex-col gap-1">
          <CheckboxGroup
            legend={t('notifications.webhooks.types')}
            options={orgTypes.map((type) => ({
              id: type,
              label: t(typeLabelKey(type) as 'notifications.label', { defaultValue: type }),
            }))}
            value={types}
            onChange={setTypes}
          />
          <p className="text-sm text-tertiary">{t('notifications.webhooks.typesHint')}</p>
        </div>
      )}
      {kind === 'webhook' && (
        <p className="text-sm text-tertiary">{t('notifications.webhooks.signature')}</p>
      )}
    </FormModal>
  );
}
