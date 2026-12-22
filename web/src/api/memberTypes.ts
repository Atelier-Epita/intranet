/** Poles of the association (fixed list on the server). */
export const POLES = [
  'tech',
  'bike',
  'textile',
  'mechanics',
  'printing_3d',
  'communication',
] as const;

export type Pole = (typeof POLES)[number];

export interface MemberPrivate {
  personal_email?: string;
  phone?: string;
  birth_date?: string;
}

/** Public card of a member (directory): no contact or private field. */
export interface DirectoryEntry {
  id: string;
  display_name: string;
  avatar_key?: string;
}

export interface Member {
  id: string;
  first_name: string;
  last_name: string;
  display_name: string;
  workspace_email: string;
  pronouns?: string;
  locale?: string;
  /** Only on the member's own profile; absent until they use the web app. */
  theme?: 'light' | 'dark';
  poles: Pole[];
  site_ids: string[];
  status: string;
  avatar_key?: string;
  created_at?: string;
  updated_at?: string;
  deleted_at?: string;
  purge_at?: string;
  erased?: boolean;
  /** The member must fill the onboarding form. */
  onboarding_required?: boolean;
  private?: MemberPrivate;
}

export interface MemberInput {
  first_name: string;
  last_name: string;
  display_name?: string;
  personal_email?: string;
  phone?: string;
  birth_date?: string;
  pronouns?: string;
  locale?: 'fr' | 'en';
  poles?: Pole[];
  site_ids?: string[];
  status?: string;
}

export type MemberPatch = Partial<Omit<MemberInput, 'status'>> & {
  avatar_key?: string;
  theme?: 'light' | 'dark';
};

/** Onboarding form of the caller. */
export type OnboardingInput = Required<
  Pick<MemberInput, 'first_name' | 'last_name' | 'personal_email' | 'phone'>
> & {
  avatar_key?: string;
  /** Saves the profile but keeps the onboarding pending. */
  draft?: boolean;
};

export interface MemberFilters {
  q?: string;
  status?: string;
  pole?: string;
  site?: string;
  include_deleted?: boolean;
}

/** Failed provisioning step. */
export type ProvisioningError =
  | 'workspace_failed'
  | 'keycloak_failed'
  | 'keycloak_link_failed'
  | 'store_failed';

export interface Provisioning {
  id: string;
  state: 'pending' | 'provisioning_failed';
  workspace_email?: string;
  member_id?: string;
  first_name?: string;
  last_name?: string;
  error?: ProvisioningError;
  attempts?: number;
  created_at?: string;
  updated_at?: string;
}

/** Result of a creation: a member (201) or a provisioning still to complete (202). */
export interface CreatedMember {
  member?: Member;
  workspace_initial_password?: string;
  provisioning?: Provisioning;
}

export interface ImportError {
  line: number;
  column?: string;
  message: string;
}

export interface ImportLine {
  line: number;
  member_id?: string;
  provisioning_id?: string;
  error?: string;
}

export interface ImportReport {
  dry_run: boolean;
  valid: number;
  errors?: ImportError[];
  lines?: ImportLine[];
}

export type BulkAction = 'update' | 'delete' | 'restore';

export interface BulkInput {
  ids: string[];
  action: BulkAction;
  status?: string;
  poles?: Pole[];
  site_ids?: string[];
}

export interface BulkResult {
  results: { id: string; ok: boolean; error?: string }[];
}

export interface Status {
  id: string;
  key: string;
  label: string;
  label_en?: string;
  auto_renew: boolean;
  position: number;
}

export type StatusInput = Omit<Status, 'id'>;

export interface Term {
  id: string;
  member_id: string;
  year: number;
  starts_at: string;
  ends_at: string;
  status: string;
  source: 'join' | 'renewal';
}

export interface Mandate {
  id: string;
  member_id: string;
  position: string;
  starts_on: string;
  ends_on?: string;
}

export type MandateInput = Omit<Mandate, 'id' | 'member_id'>;

export interface TrainingType {
  id: string;
  name: string;
  description?: string;
  tool_ids?: string[];
  category_ids?: string[];
  validity_days: number;
  site?: string;
}

export type TrainingTypeInput = Omit<TrainingType, 'id'>;

export interface Validation {
  id: string;
  member_id: string;
  training_id: string;
  training_name: string;
  validated_by: string;
  validated_at: string;
  expires_at?: string;
  revoked_at?: string;
  active: boolean;
}

export type HistoryKind =
  | 'member_created'
  | 'profile_updated'
  | 'status_changed'
  | 'member_deleted'
  | 'member_restored'
  | 'member_erased'
  | 'membership_term'
  | 'mandate'
  | 'training_validated'
  | 'training_revoked'
  | 'role_assigned'
  | 'role_unassigned';

export interface HistoryEntry {
  id: string;
  kind: HistoryKind;
  at: string;
  data?: Record<string, unknown>;
}
