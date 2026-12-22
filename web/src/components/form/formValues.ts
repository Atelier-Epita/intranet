import { useState } from 'react';

/** Values of a form and a setter merging a partial change. */
export function useFormValues<V extends object>(initial: V | (() => V)) {
  const [values, setValues] = useState(initial);
  const set = (patch: Partial<V>) => setValues((current) => ({ ...current, ...patch }));
  return [values, set] as const;
}

type StringKey<V> = { [K in keyof V]: V[K] extends string ? K : never }[keyof V] & string;

/** Links fields to the values of a form: `<TextInput label="…" {...field('title')} />`. */
export function bindFields<V extends object>(
  values: V,
  set: (patch: Partial<V>) => void,
  errors: Record<string, string>,
) {
  return (key: StringKey<V>, errorKey: string = key) => ({
    value: values[key] as string,
    onChange: (value: string) => set({ [key]: value } as Partial<V>),
    error: errors[errorKey],
  });
}
