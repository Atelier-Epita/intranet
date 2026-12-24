/** Text value of a URL search parameter; `undefined` when it is empty. Digits are parsed as a number. */
export function searchText(value: unknown): string | undefined {
  if (typeof value === 'number') return String(value);
  return typeof value === 'string' && value ? value : undefined;
}
