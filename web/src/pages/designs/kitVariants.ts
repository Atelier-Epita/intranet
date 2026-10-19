export const KIT_CONCEPTS = ['kit', 'kit-grid', 'kit-print'] as const;
export type KitConcept = (typeof KIT_CONCEPTS)[number];

export function isKitConcept(value: unknown): value is KitConcept {
  return typeof value === 'string' && KIT_CONCEPTS.some((concept) => concept === value);
}
