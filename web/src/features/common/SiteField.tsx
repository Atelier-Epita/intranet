import { SelectField } from '../../components/form/fields';
import { useSites } from '../members/queries';
import { FilterSelect } from './FilterSelect';

export interface SiteFieldProps {
  label: string;
  /** Selected site ID ('' when none). */
  value: string;
  onChange: (id: string) => void;
  /** Adds an "all sites" choice (filters). */
  allowAll?: boolean;
  error?: string;
  isRequired?: boolean;
  isDisabled?: boolean;
  className?: string;
}

/** Site choice from the organisation settings (first 200 sites). */
export function SiteField({ allowAll, ...props }: SiteFieldProps) {
  const sites = useSites();
  const options = (sites.data ?? []).map((s) => ({ id: s.id, label: s.name }));
  return allowAll ? (
    <FilterSelect {...props} options={options} />
  ) : (
    <SelectField {...props} options={options} />
  );
}
