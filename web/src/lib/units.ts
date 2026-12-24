/** Units offered when selling; any other text of 16 characters stays possible. */
export const UNITS = [
  'pièce',
  'paire',
  'lot',
  'heure',
  'jour',
  'forfait',
  'm',
  'cm',
  'mm',
  'm²',
  'kg',
  'g',
  'L',
  'mL',
] as const;

export const isKnownUnit = (unit: string) => (UNITS as readonly string[]).includes(unit);
