/** Documents signed by the members (`services/members/openapi.yaml`). */

/** A published PDF; versions never change. */
export interface DocumentVersion {
  id: string;
  document_id: string;
  number: number;
  file_id: string;
  sha256: string;
  change_note: string;
  requires_signature: boolean;
  published_at: string;
}

export interface MemberDocument {
  id: string;
  title: string;
  /** Signed before using the intranet; otherwise members are only reminded. */
  blocking: boolean;
  /** Absent until a version is published. */
  current?: DocumentVersion;
  /** Signing this version or a later one is enough. */
  required_version: number;
  created_at: string;
  updated_at: string;
  archived_at?: string;
  /** Active members (details only). */
  progress?: { signed: number; missing: number };
}

export interface DocumentInput {
  title: string;
  blocking: boolean;
}

export type DocumentPatch = Partial<DocumentInput> & { archived?: boolean };

export interface PublishInput {
  file_id: string;
  change_note: string;
  requires_signature: boolean;
}

/** Last version signed by a member. */
export interface VersionSignature {
  id: string;
  version: number;
  signed_at: string;
  file_id?: string;
  certificate_file_id?: string;
}

export type SignState = 'required' | 'outdated' | 'signed';

/** A published document seen by the member who signs it. */
export interface DocumentToSign {
  id: string;
  title: string;
  blocking: boolean;
  current: DocumentVersion;
  state: SignState;
  /** A signature is already prepared for the current version. */
  pending: boolean;
  signature?: VersionSignature;
}

export interface Signatory {
  member_id: string;
  display_name: string;
  signature?: VersionSignature;
}
