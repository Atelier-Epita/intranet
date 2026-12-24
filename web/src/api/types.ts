import type { MfaKind } from './authzTypes';

/** RFC 9457 problem details returned by the API on error. */
export interface Problem {
  type: string;
  title: string;
  status: number;
  code?: string;
  detail?: string;
  instance?: string;
  fields?: Record<string, string>;
}

/** Cursor-paginated list envelope. */
export interface Page<T> {
  items: T[];
  next_cursor?: string;
}

/** Cursor pagination query parameters. */
export interface PageParams {
  limit?: number;
  cursor?: string;
  /** Order, on the lists documenting it: a field, preceded by `-` for descending. */
  sort?: string;
}

export interface Site {
  id: string;
  name: string;
  address: string;
}

export interface PublicSettings {
  association_name: string;
  legal_name: string;
  rna: string;
  siret: string;
  address: string;
  publication_director: string;
  host_name: string;
  host_address: string;
  host_phone: string;
  contact_email: string;
  /** Public contact is an image; the legacy contact_email field is empty. */
  contact_email_image?: string;
  contact_email_alt?: { fr: string; en: string };
  sites: Site[];
}

export interface PublicEvent {
  id: string;
  title: string;
  description: string;
  starts_at: string;
  ends_at: string;
  all_day: boolean;
  site_id: string;
  location: string;
  external_guests_allowed: boolean;
  /** Private event shown as reserved: title "Réservé", empty description. */
  busy?: boolean;
}

/** Public event page (`GET /v1/public/events/{id}`). */
export interface PublicEventDetail {
  id: string;
  title: string;
  description: string;
  site_id: string;
  location: string;
  all_day: boolean;
  external_guests_allowed: boolean;
  recurring: boolean;
  /** Next occurrence ending after now; null once the series is over. */
  next?: { starts_at: string; ends_at: string } | null;
}

export interface AuthConfig {
  dev_login: boolean;
  oidc: boolean;
}

export interface Me {
  id: string;
  display_name: string;
  email: string;
  avatar_url?: string;
  locale: string;
  permissions: string[];
  can_admin_mode: boolean;
}

/** Second factors accepted by a step-up, with the passkey assertion to sign when available. */
export interface StepUpChallenge {
  methods: MfaKind[];
  webauthn?: { challenge_id: string; options: PublicKeyCredentialRequestOptionsJSON };
}

/** Proof completing a step-up. */
export type StepUpProof =
  | { kind: 'webauthn'; challenge_id: string; credential: AuthenticationResponseJSON }
  | { kind: 'totp'; code: string };

export interface SearchResult {
  type: string;
  id: string;
  title: string;
  subtitle?: string;
  url: string;
}
