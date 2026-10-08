/** Delivery channels of a notification. */
export type Channel = 'in_app' | 'email' | 'discord' | 'webhook';

export const CHANNELS: readonly Channel[] = ['in_app', 'email', 'discord', 'webhook'];

/** An in-app notification rendered in the requested locale. */
export interface AppNotification {
  id: string;
  type: string;
  title: string;
  body: string;
  params: Record<string, string>;
  link?: string;
  site_id?: string;
  created_at: string;
  read_at?: string;
}

/** Effective setting of one notification type. */
export interface PreferenceEntry {
  type: string;
  category: string;
  opt_in: boolean;
  organization: boolean;
  default_channels: Channel[];
  channels: Channel[];
  customised: boolean;
}

export interface Preferences {
  types: PreferenceEntry[];
}

export type WebhookScope = 'user' | 'organization';
export type WebhookKind = 'discord' | 'webhook';

export interface Webhook {
  id: string;
  scope: WebhookScope;
  owner_id?: string;
  kind: WebhookKind;
  name: string;
  url_hint: string;
  types: string[];
  locale: string;
  active: boolean;
  version: number;
  created_at: string;
  updated_at: string;
  last_status?: string;
  last_attempt_at?: string;
  failure_count: number;
  /** Signing secret, only returned at creation and rotation. */
  secret?: string;
}

export interface WebhookInput {
  scope: WebhookScope;
  kind: WebhookKind;
  name: string;
  url: string;
  types?: string[];
  locale?: string;
}

export interface WebhookPatch {
  name?: string;
  url?: string;
  active?: boolean;
  types?: string[];
  locale?: string;
  rotate_secret?: boolean;
}

export interface WebhookTestResult {
  delivery_id: string;
  status: 'sent' | 'failed';
  error?: string;
}

export interface Delivery {
  id: string;
  channel: Channel;
  webhook_id?: string;
  title: string;
  status: 'pending' | 'sent' | 'failed';
  attempts: number;
  last_error?: string;
  created_at: string;
  sent_at?: string;
}

export interface Broadcast {
  id: string;
  title: string;
  body: string;
  link?: string;
  sender_id: string;
  created_at: string;
}

export interface BroadcastInput {
  title: string;
  body: string;
  link?: string;
}
