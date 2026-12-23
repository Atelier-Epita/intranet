import type { ProjectPreset, ProjectPresetInput } from '../../../api/projectTypes';
import { needInput } from '../NeedsTab';
import { parseTags } from '../queries';

/** Need being typed; `key` follows its line. */
export interface PresetNeedValues {
  key: number;
  kind: ProjectPresetInput['needs'][number]['kind'];
  description: string;
  quantity: string;
  unit: string;
}

export interface PresetValues extends Omit<ProjectPresetInput, 'tags' | 'needs'> {
  tags: string;
  needs: PresetNeedValues[];
}

export const MAX_NEEDS = 50;

export function presetValues(p?: ProjectPreset, position = 0): PresetValues {
  return {
    name: p?.name ?? '',
    description: p?.description ?? '',
    purpose: p?.purpose ?? 'general',
    modules: p?.modules ?? ['needs', 'files'],
    default_module: p?.default_module ?? '',
    tags: p?.tags.join(', ') ?? '',
    needs: (p?.needs ?? []).map((n, key) => ({
      key,
      kind: n.kind,
      description: n.description,
      quantity: String(n.quantity),
      unit: n.unit ?? '',
    })),
    is_default: p?.is_default ?? false,
    position: p?.position ?? position,
  };
}

/** Checks the form as the server does; the errors of a need are at `needs[<index>].<field>`. */
export function presetInput(v: PresetValues): {
  input: ProjectPresetInput;
  errors: Record<string, string>;
} {
  const errors: Record<string, string> = {};
  const tags = parseTags(v.tags);
  if (!v.name.trim()) errors.name = 'required';
  if (tags.length > 20 || tags.some((tag) => tag.length > 32)) errors.tags = 'max';
  const needs = v.needs.flatMap((n, i) => {
    const { input, errors: found } = needInput({ ...n, status: 'planned' });
    for (const [field, code] of Object.entries(found)) errors[`needs[${i}].${field}`] = code;
    if (!input) return [];
    const { kind, description, quantity, unit } = input;
    return [{ kind, description, quantity, unit }];
  });
  // The opening module must be one of those shown.
  const opening = v.modules.find((m) => m === v.default_module);
  return {
    errors,
    input: {
      name: v.name.trim(),
      description: v.description.trim(),
      purpose: v.purpose,
      modules: v.modules,
      default_module: opening,
      tags,
      needs,
      is_default: v.is_default,
      position: v.position,
    },
  };
}
