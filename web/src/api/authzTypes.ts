export interface CatalogPermission {
  name: string;
  scope: 'global' | 'project';
  elevated: boolean;
  sensitive: boolean;
}

/** Grant of a permission on an ARN pattern. */
export interface Grant {
  permission: string;
  resource: string;
}

export interface Role {
  id: string;
  name: string;
  description?: string;
  scope: 'global' | 'project';
  project_id?: string;
  keycloak_role?: string;
  system: boolean;
  grants: Grant[];
  version?: number;
  created_at?: string;
  updated_at?: string;
}

/** Public card of a role (directory): no grants. */
export type RoleEntry = Pick<Role, 'id' | 'name' | 'scope' | 'project_id'>;

export interface RoleInput {
  name: string;
  description?: string;
  keycloak_role?: string;
  grants?: Grant[];
}

export type RolePatch = Partial<Omit<RoleInput, 'grants'>>;

export type SubjectKind = 'user' | 'api_key';

export interface Subject {
  kind: SubjectKind;
  id: string;
}

export interface Assignment {
  id: string;
  role_id: string;
  subject_kind: SubjectKind;
  subject_id: string;
  source: 'manual' | 'keycloak';
  active: boolean;
  created_at?: string;
}

export interface ApiKey {
  id: string;
  prefix: string;
  owner_kind: 'user' | 'project';
  owner_id: string;
  name: string;
  grants: Grant[];
  allowed_cidrs?: string[];
  expires_at?: string;
  last_used_at?: string;
  revoked_at?: string;
  created_at?: string;
}

/** A key with its raw secret, returned only on creation and rotation. */
export interface CreatedApiKey extends ApiKey {
  key: string;
}

export interface ApiKeyInput {
  name: string;
  grants?: Grant[];
  allowed_cidrs?: string[];
  expires_at?: string;
}

/** Second factor kind: authenticator application (TOTP) or passkey (WebAuthn). */
export type MfaKind = 'totp' | 'webauthn';

/** A confirmed second factor of the caller. */
export interface MfaFactor {
  id: string;
  kind: MfaKind;
  name: string;
  created_at: string;
  last_used_at?: string;
}

/** TOTP factor awaiting its first code; the secret is returned only here. */
export interface TotpEnrolment {
  id: string;
  secret: string;
  otpauth_uri: string;
}

/** Passkey registration ceremony started by the server. */
export interface PasskeyRegistration {
  challenge_id: string;
  options: PublicKeyCredentialCreationOptionsJSON;
}

export interface Login {
  id: string;
  user_id: string;
  time: string;
  ip?: string;
  user_agent?: string;
  outcome: 'success' | 'failure';
  reason?: string;
  source?: 'gateway' | 'keycloak';
}

export interface Organization {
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
}

export interface AuditRecord {
  id: string;
  time: string;
  service: string;
  action: string;
  resource?: string;
  outcome: 'success' | 'denied' | 'failure';
  actor_kind: 'anonymous' | 'user' | 'api_key' | 'service';
  actor_id?: string;
  owner_kind?: string;
  owner_id?: string;
  admin_mode?: boolean;
  ip?: string;
  request_id?: string;
  trace_id?: string;
  refs?: Record<string, string>;
  verified?: boolean;
}

export interface AuditFilters {
  actor_id?: string;
  resource?: string;
  action?: string;
  from?: string;
  to?: string;
}
