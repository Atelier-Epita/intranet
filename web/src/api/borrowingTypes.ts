/** Types of the borrowing API (`services/borrowing/openapi.yaml`). */

export const SHEET_STATUSES = [
  'draft',
  'awaiting_signature',
  'pending_approval',
  'checked_out',
  'partially_returned',
  'returned',
  'cancelled',
] as const;
export type SheetStatus = (typeof SHEET_STATUSES)[number];

export const PERSON_STATUSES = ['active', 'archived', 'erased'] as const;
export type PersonStatus = (typeof PERSON_STATUSES)[number];

export const DOCUMENT_TYPES = ['fr_id_card', 'epita_card', 'other'] as const;
export type DocumentType = (typeof DOCUMENT_TYPES)[number];

export type BorrowerKind = 'member' | 'external';

export interface ExtractedIdentity {
  document_type: 'fr_id_card' | 'epita_card' | 'unknown';
  first_name: string;
  last_name: string;
  birth_date: string | null;
  confidence: number;
  warnings: string[];
}

export interface PersonInput {
  first_name: string;
  last_name: string;
  birth_date: string;
  email?: string;
  phone?: string;
  document_type: DocumentType;
  site_id: string;
}

export type PersonPatch = Partial<Omit<PersonInput, 'site_id'>>;

export interface Person {
  id: string;
  display_name: string;
  document_type: DocumentType;
  member_id?: string;
  site_ids: string[];
  channels: ('email' | 'phone')[];
  has_photo: boolean;
  status: PersonStatus;
  archive_at?: string;
  shred_at?: string;
  created_at: string;
  updated_at: string;
}

export interface Identity {
  id: string;
  first_name: string;
  last_name: string;
  birth_date: string;
  email?: string;
  phone?: string;
  document_type: DocumentType;
  has_photo: boolean;
}

export interface BorrowerInput {
  kind: BorrowerKind;
  member_id?: string;
  display_name?: string;
  person_id?: string;
}

export interface SheetInput {
  site_id: string;
  project_id?: string;
  borrower: BorrowerInput;
  item_ids: string[];
  due_at: string;
  purpose?: string;
}

export interface SheetPatch {
  item_ids?: string[];
  due_at?: string;
  purpose?: string;
  checkout_photo_ids?: string[];
}

export interface Line {
  item_id: string;
  name: string;
  short_code?: string;
  returned_at?: string;
  return_id?: string;
}

export interface Return {
  id: string;
  item_ids: string[];
  photo_ids: string[];
  condition_note?: string;
  returned_by: string;
  at: string;
}

export interface Sheet {
  id: string;
  version: number;
  site_id: string;
  project_id?: string;
  borrower: {
    kind: BorrowerKind;
    member_id?: string;
    person_id?: string;
    display_name: string;
    erased?: boolean;
  };
  lines: Line[];
  due_at: string;
  overdue: boolean;
  purpose?: string;
  status: SheetStatus;
  checkout_photo_ids: string[];
  /** Signature request in progress (`awaiting_signature`). */
  signing?: { requested_at: string };
  /** Signed PDF and signing certificate (files of the sheet). */
  signature?: {
    file_id: string;
    certificate_file_id?: string;
    signer_name: string;
    signed_at: string;
  };
  returns: Return[];
  reminders: { due_soon_at?: string; overdue_at?: string };
  created_by: string;
  created_at: string;
  updated_at: string;
  submitted_at?: string;
  approved_at?: string;
  approved_by?: string;
  returned_at?: string;
  cancelled_at?: string;
}

export interface SigningSession {
  token: string;
  signing_url: string;
  /** PNG data URL of `signing_url`. */
  qr: string;
}

export interface SheetFilters {
  status?: SheetStatus;
  site?: string;
  q?: string;
  overdue?: boolean;
  mine?: boolean;
  item_id?: string;
  person_id?: string;
}

export interface ReturnInput {
  item_ids: string[];
  photo_ids?: string[];
  condition_note?: string;
}

export interface Suggestion {
  code: string;
  image_index: number;
  item_id: string;
  name: string;
  short_code?: string;
  status: string;
  available: boolean;
  on_sheet: boolean;
  returned: boolean;
}

export interface Detection {
  codes: { image_index: number; text: string; format: string }[];
  suggestions: Suggestion[];
  unresolved: string[];
}
