import type {
  Attribute,
  AttributeType,
  Category,
  CategoryDefaults,
  CategoryInput,
  ProductKind,
  Sourcing,
} from '../../api/salesTypes';
import type { FieldErrors } from '../../components/form/errors';
import {
  type FieldValues,
  fieldsInput,
  fieldValues,
  type GroupValues,
  groupsInput,
  groupValues,
  optionErrorCode,
  type TaskValues,
  tasksInput,
  taskValues,
} from './optionForm';
import { type RuleValues, ruleInput, ruleValues } from './pricing';
import { recode } from './recode';
import { canBeAxis } from './variantForm';

const KEY_RE = /^[a-z][a-z0-9_]{0,39}$/;
export const MAX_ATTRIBUTES = 30;

export interface AttributeValues {
  key: string;
  label: string;
  type: AttributeType;
  required: boolean;
  /** Enum options, one per line or comma-separated. */
  options: string;
  /** Axis of the variants of the new articles. */
  variant: boolean;
}

/** Default settings; '' and an empty list keep the ones of the parent. */
export interface DefaultsValues {
  kind: ProductKind | '';
  unit: string;
  vat: string;
  sourcing: Sourcing | '';
  tasks: TaskValues[];
  rule: RuleValues;
  cost_vat: string;
}

export interface CategoryValues {
  name: string;
  description: string;
  parent_id: string;
  attributes: AttributeValues[];
  option_groups: GroupValues[];
  fields: FieldValues[];
  defaults: DefaultsValues;
}

export const attributeValues = (attributes: readonly Attribute[]): AttributeValues[] =>
  attributes.map((a) => ({
    key: a.key,
    label: a.label,
    type: a.type,
    required: a.required,
    options: (a.options ?? []).join('\n'),
    variant: a.variant ?? false,
  }));

/** Form state of a category; `parent` is the one of a new category. */
export function categoryValues(c?: Category, parent = '', lang = 'fr'): CategoryValues {
  return {
    name: c?.name ?? '',
    description: c?.description ?? '',
    parent_id: c?.parent_id ?? parent,
    attributes: attributeValues(c?.attributes ?? []),
    option_groups: groupValues(c?.option_groups),
    fields: fieldValues(c?.fields),
    defaults: {
      kind: c?.defaults?.kind ?? '',
      unit: c?.defaults?.unit ?? '',
      vat: typeof c?.defaults?.vat_rate_bp === 'number' ? String(c.defaults.vat_rate_bp) : '',
      sourcing: c?.defaults?.sourcing ?? '',
      tasks: taskValues(c?.defaults?.tasks),
      rule: ruleValues(c?.defaults?.pricing, '', lang),
      cost_vat:
        typeof c?.defaults?.cost_vat_rate_bp === 'number'
          ? String(c.defaults.cost_vat_rate_bp)
          : '',
    },
  };
}

function splitOptions(raw: string): string[] {
  return [
    ...new Set(
      raw
        .split(/[\n,]/)
        .map((o) => o.trim())
        .filter(Boolean),
    ),
  ];
}

function defaultsInput(v: DefaultsValues, errors: FieldErrors): CategoryDefaults {
  return {
    kind: v.kind,
    unit: v.unit.trim(),
    vat_rate_bp: v.vat ? Number(v.vat) : null,
    sourcing: v.sourcing,
    tasks: tasksInput(v.tasks, errors, 'defaults.tasks'),
    pricing: ruleInput(v.rule, 'defaults.pricing.', errors, { typed: false }),
    cost_vat_rate_bp: v.cost_vat ? Number(v.cost_vat) : null,
  };
}

/** Converts the form state to an API input; `input` is undefined when a field is invalid. */
export function categoryInput(
  v: CategoryValues,
  inheritedFields: Iterable<string> = [],
): { input?: CategoryInput; errors: FieldErrors } {
  const errors: FieldErrors = {};
  if (!v.name.trim()) errors.name = 'required';
  if (v.attributes.length > MAX_ATTRIBUTES) errors.attributes = 'max';
  const keys = new Set<string>();
  const attributes = v.attributes.map((a, i) => {
    const at = `attributes[${i}].`;
    const key = a.key.trim();
    if (!KEY_RE.test(key)) errors[`${at}key`] = key ? 'attribute_key' : 'required';
    else if (keys.has(key)) errors[`${at}key`] = 'duplicate';
    keys.add(key);
    if (!a.label.trim()) errors[`${at}label`] = 'required';
    const options = a.type === 'enum' ? splitOptions(a.options) : [];
    if (a.type === 'enum' && options.length === 0) errors[`${at}options`] = 'required';
    return {
      key,
      label: a.label.trim(),
      type: a.type,
      required: a.required,
      ...(a.type === 'enum' ? { options } : {}),
      ...(a.variant && canBeAxis(a) && { variant: true }),
    };
  });
  const option_groups = groupsInput(v.option_groups, errors);
  const fields = fieldsInput(v.fields, errors, inheritedFields);
  const defaults = defaultsInput(v.defaults, errors);
  if (Object.keys(errors).length > 0) return { errors };
  return {
    errors,
    input: {
      name: v.name.trim(),
      description: v.description.trim(),
      parent_id: v.parent_id,
      attributes,
      option_groups,
      fields,
      defaults,
    },
  };
}

/** Maps the server codes that need a specific message. */
export const categoryFieldErrors = (errors: FieldErrors) =>
  recode(errors, (key, code) => {
    if (code === 'format' && /^attributes\[\d+\]\.key$/.test(key)) return 'attribute_key';
    if (code === 'range' && key === 'defaults.pricing.value') return 'markup';
    return optionErrorCode(key, code) ?? code;
  });
