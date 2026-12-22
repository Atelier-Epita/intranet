import type { FieldErrors } from '../../components/form/errors';

/** Replaces validation codes that are ambiguous out of context by specific ones. */
export function recode(
  errors: FieldErrors,
  code: (key: string, code: string) => string,
): FieldErrors {
  return Object.fromEntries(Object.entries(errors).map(([key, c]) => [key, code(key, c)]));
}
