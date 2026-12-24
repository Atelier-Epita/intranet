import { Button } from '@ui/base/buttons/button';
import { ButtonUtility } from '@ui/base/buttons/button-utility';
import { Plus, Trash01 } from '@untitledui/icons';
import type { ReactNode } from 'react';
import { useErrorMessage } from '../../components/form/errors';

/** Edits a list held by a form. */
export function rowEditor<T>(rows: readonly T[], onChange: (rows: T[]) => void) {
  return {
    add: (row: T) => onChange([...rows, row]),
    addAll: (added: readonly T[]) => onChange([...rows, ...added]),
    update: (i: number, patch: Partial<T>) =>
      onChange(rows.map((row, j) => (j === i ? { ...row, ...patch } : row))),
    remove: (i: number) => onChange(rows.filter((_, j) => j !== i)),
  };
}

export interface SectionProps {
  title: string;
  hint?: string;
  /** Validation code of the whole list. */
  error?: string;
  children: ReactNode;
}

/** Titled fieldset of a catalogue form. */
export function Section({ title, hint, error, children }: SectionProps) {
  const message = useErrorMessage();
  return (
    <fieldset className="m-0 flex min-w-0 flex-col gap-4 border-0 border-secondary border-t p-0 pt-4">
      <legend className="float-left mb-1 w-full font-semibold text-md text-primary">{title}</legend>
      {hint && <p className="-mt-2 text-sm text-tertiary">{hint}</p>}
      {error && (
        <p role="alert" className="text-error-primary text-sm">
          {message(error)}
        </p>
      )}
      {children}
    </fieldset>
  );
}

export interface RowButtonProps {
  label: string;
  onPress: () => void;
  isDisabled?: boolean;
}

export function AddButton({ label, ...props }: RowButtonProps) {
  return (
    <Button className="self-start" color="secondary" size="sm" iconLeading={Plus} {...props}>
      {label}
    </Button>
  );
}

export function RemoveButton({ label, onPress }: RowButtonProps) {
  return (
    <ButtonUtility
      className="mb-1.5 self-end"
      color="tertiary"
      size="xs"
      icon={Trash01}
      tooltip={label}
      aria-label={label}
      onPress={onPress}
    />
  );
}
