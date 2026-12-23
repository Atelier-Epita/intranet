import type {
  FieldType,
  Personalization,
  PersonalizationField,
  PersonalizationFile,
} from '../../api/personalizationTypes';

/** File of a line: stored, or picked in this form and not uploaded yet (`file`). */
export interface FileValue extends PersonalizationFile {
  file?: File;
}

/** What a line of a form holds for a field. */
export interface PersonalizationValue {
  key: string;
  label: string;
  type: FieldType;
  text: string;
  files: FileValue[];
}

/** Longest text the services accept, and the limit of a field without its own. */
const MAX_TEXT = 2000;
const DEFAULT_TEXT = 500;

export interface FieldEntry extends PersonalizationValue {
  required: boolean;
  help?: string;
  maxLength: number;
  maxFiles: number;
}

export const valuesFrom = (saved: readonly Personalization[] | undefined): PersonalizationValue[] =>
  (saved ?? []).map((p) => ({
    key: p.key,
    label: p.label,
    type: p.type,
    text: p.text ?? '',
    files: [...(p.files ?? [])],
  }));

export const isFilled = (v: Pick<PersonalizationValue, 'text' | 'files'>) =>
  v.text.trim() !== '' || v.files.length > 0;

/**
 * Fields of the article with their values, then the values of fields it no longer has (no file can be
 * added to those).
 */
export function entriesOf(
  fields: readonly PersonalizationField[],
  values: readonly PersonalizationValue[],
): FieldEntry[] {
  const known = new Set(fields.map((f) => f.key));
  return [
    ...fields.map((f) => {
      const value = values.find((v) => v.key === f.key);
      return {
        key: f.key,
        label: f.label,
        type: f.type,
        text: value?.text ?? '',
        files: value?.files ?? [],
        required: f.required,
        help: f.help,
        maxLength: f.max_length || DEFAULT_TEXT,
        maxFiles: f.max_files || 1,
      };
    }),
    ...values
      .filter((v) => !known.has(v.key))
      .map((v) => ({ ...v, required: false, maxLength: MAX_TEXT, maxFiles: v.files.length })),
  ];
}

/** Replaces the value of a field. */
export function withValue(
  values: readonly PersonalizationValue[],
  { key, label, type, text, files }: PersonalizationValue,
): PersonalizationValue[] {
  const next = { key, label, type, text, files };
  return values.some((v) => v.key === key)
    ? values.map((v) => (v.key === key ? next : v))
    : [...values, next];
}

/** Required fields without a value. */
export const missingFields = (
  fields: readonly PersonalizationField[],
  values: readonly Pick<PersonalizationValue, 'key' | 'text' | 'files'>[],
) => fields.filter((f) => f.required && !values.some((v) => v.key === f.key && isFilled(v)));

/** Every file of some lines, once. */
export function filesOf(
  lines: readonly { personalization: readonly PersonalizationValue[] }[],
): FileValue[] {
  const byId = new Map<string, FileValue>();
  for (const line of lines) {
    for (const value of line.personalization) for (const f of value.files) byId.set(f.id, f);
  }
  return [...byId.values()];
}

export const isImage = (f: Pick<PersonalizationFile, 'content_type'>) =>
  f.content_type.startsWith('image/');

let picked = 0;

/** File picked in the form, kept in memory until the document exists. */
export const localFile = (file: File): FileValue => ({
  id: `local-${++picked}`,
  name: file.name,
  content_type: file.type || 'application/octet-stream',
  file,
});
