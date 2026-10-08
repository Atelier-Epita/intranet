import { useId } from 'react';
import { useTranslation } from 'react-i18next';

export interface FilterSelectProps {
  label: string;
  value: string;
  onChange: (value: string) => void;
  /** Option values with their labels. */
  options: readonly { value: string; label: string }[];
  /** Label of the empty option (defaults to "all"); none when null. */
  emptyLabel?: string | null;
}

/** Labelled select used by the list filters and forms of the devices module. */
export function FilterSelect({ label, value, onChange, options, emptyLabel }: FilterSelectProps) {
  const { t } = useTranslation();
  const id = useId();
  return (
    <div className="field">
      <label htmlFor={id}>{label}</label>
      <select id={id} className="input" value={value} onChange={(e) => onChange(e.target.value)}>
        {emptyLabel !== null && <option value="">{emptyLabel ?? t('devices.filters.all')}</option>}
        {options.map((o) => (
          <option key={o.value} value={o.value}>
            {o.label}
          </option>
        ))}
      </select>
    </div>
  );
}
