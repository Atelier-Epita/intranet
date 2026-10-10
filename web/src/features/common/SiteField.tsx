import { SelectField } from '../../components/form/fields';
import { useSites } from '../members/queries';
import { FilterSelect } from './FilterSelect';
import { useSiteDefault } from './useSiteDefault';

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
  placeholder?: string;
  /** Opt in for creation forms only; existing values and manual choices win. */
  defaultToMember?: boolean;
}

/** Site choice from the organisation settings (first 200 sites). */
export function SiteField({ allowAll, defaultToMember = false, ...props }: SiteFieldProps) {
  const sites = useSites();
  const onChange = useSiteDefault(
    props.value,
    props.onChange,
    sites.data,
    defaultToMember && !allowAll && !props.isDisabled,
  );
  const options = (sites.data ?? []).map((s) => ({ id: s.id, label: s.name }));
  return allowAll ? (
    <FilterSelect {...props} options={options} />
  ) : (
    <SelectField {...props} onChange={onChange} options={options} />
  );
}
