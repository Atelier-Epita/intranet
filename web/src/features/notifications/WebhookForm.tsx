import { useQuery } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createWebhook, getPreferences } from '../../api/notifications';
import type { Webhook, WebhookKind, WebhookScope } from '../../api/notificationTypes';
import { CheckboxGroup } from '../../components/form/CheckboxGroup';
import { FormModal } from '../../components/form/FormModal';
import { SelectField, TextInput } from '../../components/form/fields';
import { useFormSave } from '../../components/form/useFormSave';
import { notificationKeys, useTypeLabel } from './queries';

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
  const typeLabel = useTypeLabel();
  const prefs = useQuery({
    queryKey: notificationKeys.prefs,
    queryFn: ({ signal }) => getPreferences(signal),
    enabled: scope === 'organization',
  });
  const orgTypes = (prefs.data?.types ?? []).filter((p) => p.organization).map((p) => p.type);
  const { errors, modal } = useFormSave({
    validate: () => ({
      input: {
        scope,
        kind,
        name: name.trim(),
        url: url.trim(),
        locale,
        types: scope === 'organization' ? types : undefined,
      },
      errors: { name: name.trim() ? undefined : 'required', url: webhookUrlError(kind, url) },
    }),
    save: createWebhook,
    success: null,
    onSaved: onCreated,
  });

  return (
    <FormModal
      {...modal}
      onClose={onClose}
      title={t('notifications.webhooks.create')}
      size={scope === 'organization' ? 'lg' : 'md'}
      submitLabel={t('notifications.webhooks.submit')}
    >
      <div className="grid @md:grid-cols-2 gap-4">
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
          error={errors.name}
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
        error={errors.url}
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
              label: typeLabel(type),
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
