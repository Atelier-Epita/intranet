import type { FieldType, PersonalizationField } from '../../api/personalizationTypes';
import type { OptionGroup, TaskMode, TaskTemplate } from '../../api/salesTypes';
import type { FieldErrors } from '../../components/form/errors';

/** Option groups, personalisation fields and tasks edited by the category and product forms. */

export const MAX_FIELDS = 20;
const DEFAULT_LENGTH = 500;
const MAX_LENGTH = 2000;
const MAX_FILES = 10;

/** Suggests a key from a label ("Taille du motif" → "taille_du_motif"). */
export function keyFromLabel(label: string): string {
  return label
    .normalize('NFD')
    .replace(/[̀-ͯ]/g, '')
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '_')
    .replace(/^[^a-z]+|_+$/g, '')
    .slice(0, 40);
}

export interface FieldValues {
  /** Kept once saved: the orders refer to it. Empty for a new field. */
  key: string;
  label: string;
  type: FieldType;
  required: boolean;
  help: string;
  max_length: string;
  max_files: string;
}

export const EMPTY_FIELD: FieldValues = {
  key: '',
  label: '',
  type: 'text',
  required: false,
  help: '',
  max_length: String(DEFAULT_LENGTH),
  max_files: '1',
};

export const fieldValues = (fields: readonly PersonalizationField[] = []): FieldValues[] =>
  fields.map((f) => ({
    key: f.key,
    label: f.label,
    type: f.type,
    required: f.required,
    help: f.help ?? '',
    max_length: String(f.max_length || DEFAULT_LENGTH),
    max_files: String(f.max_files || 1),
  }));

function count(value: string, max: number): number | undefined {
  const n = Number(value.trim());
  return value.trim() && Number.isInteger(n) && n >= 1 && n <= max ? n : undefined;
}

/** Key of a new field, different from the ones already used here or inherited. */
function freeKey(label: string, taken: ReadonlySet<string>): string {
  const base = keyFromLabel(label).slice(0, 36) || 'field';
  let key = base;
  for (let n = 2; taken.has(key); n++) key = `${base}_${n}`;
  return key;
}

/** Fields to send; `inherited` keys are not reused by the new fields. Problems go to `errors`. */
export function fieldsInput(
  values: readonly FieldValues[],
  errors: FieldErrors,
  inherited: Iterable<string> = [],
): PersonalizationField[] {
  if (values.length > MAX_FIELDS) errors.fields = 'count';
  const taken = new Set([...inherited, ...values.map((f) => f.key).filter(Boolean)]);
  return values.map((f, i) => {
    const at = `fields[${i}].`;
    const label = f.label.trim();
    if (!label) errors[`${at}label`] = 'required';
    const key = f.key || freeKey(label, taken);
    taken.add(key);
    const field: PersonalizationField = { key, label, type: f.type, required: f.required };
    if (f.help.trim()) field.help = f.help.trim();
    const [limit, max] =
      f.type === 'text'
        ? (['max_length', MAX_LENGTH] as const)
        : (['max_files', MAX_FILES] as const);
    const n = count(f[limit], max);
    if (n === undefined) errors[at + limit] = `${limit}_range`;
    else field[limit] = n;
    return field;
  });
}

export interface GroupValues {
  category_id: string;
  required: boolean;
  /** '' for no limit. */
  max: string;
}

export const groupValues = (groups: readonly OptionGroup[] = []): GroupValues[] =>
  groups.map((g) => ({
    category_id: g.category_id,
    required: g.required,
    max: g.max ? String(g.max) : '',
  }));

/** Option groups to send. Problems go to `errors`. */
export function groupsInput(values: readonly GroupValues[], errors: FieldErrors): OptionGroup[] {
  const seen = new Set<string>();
  return values.map((g, i) => {
    const at = `option_groups[${i}].`;
    if (!g.category_id) errors[`${at}category_id`] = 'required';
    else if (seen.has(g.category_id)) errors[`${at}category_id`] = 'duplicate';
    seen.add(g.category_id);
    const max = g.max.trim() ? count(g.max, 100) : 0;
    if (max === undefined) errors[`${at}max`] = 'option_max';
    return { category_id: g.category_id, required: g.required, max: max ?? 0 };
  });
}

export interface TaskValues {
  name: string;
  mode: TaskMode;
  description: string;
}

export const taskValues = (tasks: readonly TaskTemplate[] = []): TaskValues[] =>
  tasks.map((t) => ({ name: t.name, mode: t.mode, description: t.description ?? '' }));

/** Tasks to send; `at` is the prefix of their error keys. Problems go to `errors`. */
export function tasksInput(
  values: readonly TaskValues[],
  errors: FieldErrors,
  at = 'tasks',
): TaskTemplate[] {
  const names = new Set<string>();
  return values.map((t, i) => {
    const name = t.name.trim();
    if (!name) errors[`${at}[${i}].name`] = 'required';
    else if (names.has(name.toLowerCase())) errors[`${at}[${i}].name`] = 'duplicate';
    names.add(name.toLowerCase());
    return {
      name,
      mode: t.mode,
      ...(t.description.trim() ? { description: t.description.trim() } : {}),
    };
  });
}

/** Messages of the server codes on the fields, groups and category placement. */
export function optionErrorCode(key: string, code: string): string | undefined {
  if (code === 'range' && /\.max_length$/.test(key)) return 'max_length_range';
  if (code === 'range' && /\.max_files$/.test(key)) return 'max_files_range';
  if (code === 'range' && /^option_groups\[\d+\]\.max$/.test(key)) return 'option_max';
  if (key === 'parent_id' && (code === 'depth' || code === 'max')) return 'depth';
  return undefined;
}

/** Error codes under `at` with the prefix removed ("defaults.unit" → "unit"). */
export function errorsUnder(errors: FieldErrors, at: string): FieldErrors {
  return Object.fromEntries(
    Object.entries(errors)
      .filter(([key]) => key.startsWith(at))
      .map(([key, code]) => [key.slice(at.length), code]),
  );
}
