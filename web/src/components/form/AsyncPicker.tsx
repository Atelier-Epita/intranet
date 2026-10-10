import { useQuery } from '@tanstack/react-query';
import { ComboBox } from '@ui/base/select/combobox';
import { SelectItem } from '@ui/base/select/select-item';
import { type ReactNode, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useDebouncedValue } from '../../lib/useDebouncedValue';
import { useErrorMessage } from './errors';

export interface AsyncPickerProps<T> {
  /** Visible label; omit it only when `aria-label` names the picker. */
  label?: string;
  'aria-label'?: string;
  /** Input id (lets an external `<label htmlFor>` point at the picker). */
  id?: string;
  /** Selected id ('' when none). */
  value: string;
  onChange: (id: string, item?: T) => void;
  /** Server search (cursor-paginated APIs: return the first page items). */
  search: (query: string, signal: AbortSignal) => Promise<T[]>;
  /** Cache key prefix of the search, e.g. `['projects', 'picker', site]`. */
  queryKey: readonly unknown[];
  getId: (item: T) => string;
  getLabel: (item: T) => string;
  getDescription?: (item: T) => string | undefined;
  /** Display label of the current `value` (resolved by the caller, e.g. from a detail query). */
  selectedLabel?: string;
  minChars?: number;
  placeholder?: string;
  error?: string;
  hint?: ReactNode;
  isRequired?: boolean;
  isDisabled?: boolean;
  className?: string;
}

/**
 * Search-as-you-type picker (Untitled combobox on React Aria) for large server collections:
 * members, projects, items… Initial suggestions on focus, then debounced search and cancellation.
 */
export function AsyncPicker<T>({
  label,
  'aria-label': ariaLabel,
  id,
  value,
  onChange,
  search,
  queryKey,
  getId,
  getLabel,
  getDescription,
  selectedLabel,
  minChars = 2,
  placeholder,
  error,
  hint,
  isRequired,
  isDisabled,
  className,
}: AsyncPickerProps<T>) {
  const { t } = useTranslation();
  const message = useErrorMessage()(error);
  const [text, setText] = useState(selectedLabel ?? '');
  const [shownLabel, setShownLabel] = useState(selectedLabel);
  if (shownLabel !== selectedLabel) {
    // The caller resolved (or changed) the label of the current value.
    setShownLabel(selectedLabel);
    setText(selectedLabel ?? '');
  }
  const query = useDebouncedValue(text === selectedLabel ? '' : text.trim(), 300);
  const enabled = !isDisabled && (query === '' || query.length >= minChars);
  const results = useQuery({
    queryKey: [...queryKey, query],
    queryFn: ({ signal }) => search(query, signal),
    enabled,
  });
  const found = enabled ? (results.data ?? []) : [];
  const items = found.map((item) => ({
    id: getId(item),
    label: getLabel(item),
    supportingText: getDescription?.(item),
  }));

  let status: string | undefined;
  if (text.trim().length > 0 && text.trim().length < minChars && text !== selectedLabel) {
    status = t('ui.picker.typeToSearch', { count: minChars });
  } else if (enabled && results.isFetching) status = t('ui.picker.loading');
  else if (enabled && results.isSuccess && items.length === 0) status = t('ui.picker.noResults');

  return (
    <ComboBox
      label={label}
      aria-label={ariaLabel}
      id={id}
      className={className}
      placeholder={placeholder}
      shortcut={false}
      items={items}
      inputValue={text}
      onInputChange={setText}
      selectedKey={value || null}
      onSelectionChange={(key) => {
        if (key === null) return;
        const item = found.find((i) => getId(i) === String(key));
        setText(item ? getLabel(item) : text);
        onChange(String(key), item);
      }}
      menuTrigger="focus"
      allowsEmptyCollection
      isRequired={isRequired}
      isDisabled={isDisabled}
      isInvalid={Boolean(error)}
      validationBehavior="aria"
      hint={message ?? status ?? (typeof hint === 'string' ? hint : undefined)}
    >
      {(item) => (
        <SelectItem id={item.id} label={item.label} supportingText={item.supportingText} />
      )}
    </ComboBox>
  );
}
