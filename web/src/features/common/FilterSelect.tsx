import { useTranslation } from 'react-i18next';
import { SelectField, type SelectFieldProps } from '../../components/form/fields';

const ALL = '__all';

export interface FilterSelectProps extends SelectFieldProps {
  /** Text of the first choice, whose value is '' (default "Tous"). */
  allLabel?: string;
}

/** Select whose first choice stands for "no restriction" and gives an empty value. */
export function FilterSelect({ value, onChange, options, allLabel, ...props }: FilterSelectProps) {
  const { t } = useTranslation();
  return (
    <SelectField
      {...props}
      options={[{ id: ALL, label: allLabel ?? t('ui.filters.all') }, ...options]}
      value={value || ALL}
      onChange={(id) => onChange(id === ALL ? '' : id)}
    />
  );
}
