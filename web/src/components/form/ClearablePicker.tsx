import { useQuery } from '@tanstack/react-query';
import { ButtonUtility } from '@ui/base/buttons/button-utility';
import { cx } from '@ui/utils/cx';
import { XClose } from '@untitledui/icons';
import { useState } from 'react';
import { AsyncPicker, type AsyncPickerProps } from './AsyncPicker';

/** Props a picker built on `ClearablePicker` passes through. */
export type PickerProps<T = never> = Pick<
  AsyncPickerProps<T>,
  | 'value'
  | 'onChange'
  | 'label'
  | 'aria-label'
  | 'error'
  | 'hint'
  | 'isRequired'
  | 'isDisabled'
  | 'className'
>;

export interface ClearablePickerProps<T>
  extends Omit<AsyncPickerProps<T>, 'getId' | 'selectedLabel'> {
  /** Loads the current value to show its label (its id is shown until then, or on failure). */
  resolve: (id: string, signal: AbortSignal) => Promise<T | null>;
  /** Cache key of the resolved item, usually its detail key. */
  resolveKey: readonly unknown[];
  clearLabel: string;
}

/** AsyncPicker with a clear button, showing the label of a value picked here or resolved. */
export function ClearablePicker<T extends { id: string }>({
  resolve,
  resolveKey,
  clearLabel,
  className,
  ...props
}: ClearablePickerProps<T>) {
  const { value, onChange, getLabel, label, hint, error, isDisabled } = props;
  const [picked, setPicked] = useState<T>();
  const known = picked?.id === value ? picked : undefined;
  const resolved = useQuery({
    queryKey: resolveKey,
    queryFn: ({ signal }) => resolve(value, signal),
    enabled: Boolean(value) && !known,
    retry: false,
    staleTime: 5 * 60_000,
  });
  const current = known ?? resolved.data;
  return (
    <div className={cx('flex min-w-0 items-end gap-1', className)}>
      <AsyncPicker<T>
        {...props}
        className="min-w-0 flex-1"
        aria-label={label ? undefined : props['aria-label']}
        selectedLabel={value ? (current ? getLabel(current) : value) : undefined}
        onChange={(id, item) => {
          if (item) setPicked(item);
          onChange(id, item);
        }}
        getId={(item) => item.id}
      />
      {value && !isDisabled && (
        <ButtonUtility
          className={cx('mb-1.5', (hint || error) && 'mb-8')}
          color="tertiary"
          size="xs"
          icon={XClose}
          tooltip={clearLabel}
          aria-label={clearLabel}
          onPress={() => onChange('')}
        />
      )}
    </div>
  );
}
