/** Text value of a URL search parameter; `undefined` when it is empty or not a string. */
export function searchText(value: unknown): string | undefined {
  return typeof value === 'string' && value ? value : undefined;
}
