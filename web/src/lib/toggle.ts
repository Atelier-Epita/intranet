/** Moves `value` in or out of a selection. */
export function toggle<T>(selection: readonly T[], value: T, on: boolean): T[] {
  const rest = selection.filter((x) => x !== value);
  return on ? [...rest, value] : rest;
}
