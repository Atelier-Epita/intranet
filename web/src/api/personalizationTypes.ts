/** Personalisation of a sold article, shared by the sales, finance and projects services. */

export const FIELD_TYPES = ['text', 'file', 'image'] as const;
export type FieldType = (typeof FIELD_TYPES)[number];

/** Field to fill in when the article is sold, declared by a category or a product. */
export interface PersonalizationField {
  key: string;
  label: string;
  type: FieldType;
  required: boolean;
  help?: string;
  /** `text` only (default 500, at most 2000). */
  max_length?: number;
  /** `file` and `image` only (default 1, at most 10). */
  max_files?: number;
}

/** Value sent for a field: `text`, or the IDs of uploaded files. */
export interface PersonalizationInput {
  key: string;
  text?: string;
  file_ids?: string[];
}

export interface PersonalizationFile {
  id: string;
  name: string;
  content_type: string;
  sha256?: string;
}

/** Value kept by a line or a production item: a snapshot of the field and what was given. */
export interface Personalization {
  key: string;
  label: string;
  type: FieldType;
  text?: string;
  files?: PersonalizationFile[];
}
