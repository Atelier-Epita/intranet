import { useTranslation } from 'react-i18next';
import { SelectField, type SelectOption } from '../../components/form/fields';

const ALL = '__all';

export interface FilterSelectProps {
  label: string;
  /** Selected id ('' for "all"). */
  value: string;
  onChange: (id: string) => void;
  options: readonly SelectOption[];
  className?: string;
}

/** List filter: a select whose first choice ("Tous") clears the filter. */
export function FilterSelect({ value, onChange, options, ...props }: FilterSelectProps) {
  const { t } = useTranslation();
  return (
    <SelectField
      {...props}
      options={[{ id: ALL, label: t('ui.filters.all') }, ...options]}
      value={value || ALL}
      onChange={(id) => onChange(id === ALL ? '' : id)}
    />
  );
}
