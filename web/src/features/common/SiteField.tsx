import { useTranslation } from 'react-i18next';
import { SelectField, type SelectFieldProps } from '../../components/form/fields';
import { useSites } from '../members/queries';
import { FilterSelect } from './FilterSelect';
import { useSiteDefault } from './useSiteDefault';

export interface SiteFieldProps extends Omit<SelectFieldProps, 'label' | 'options'> {
  /** Default "Site". */
  label?: string;
  /** Adds a first choice with an empty value: "Tous", or the given text. */
  allowAll?: boolean | string;
  /** Opt in for creation forms only; existing values and manual choices win. */
  defaultToMember?: boolean;
}

/** Site choice from the organisation settings (first 200 sites). */
export function SiteField({ allowAll, defaultToMember = false, ...rest }: SiteFieldProps) {
  const { t } = useTranslation();
  const sites = useSites();
  const onChange = useSiteDefault(
    rest.value,
    rest.onChange,
    sites.data,
    defaultToMember && !allowAll && !rest.isDisabled,
  );
  const props = {
    ...rest,
    label: rest.label ?? t('ui.fields.site'),
    options: (sites.data ?? []).map((s) => ({ id: s.id, label: s.name })),
  };
  return allowAll ? (
    <FilterSelect {...props} allLabel={allowAll === true ? undefined : allowAll} />
  ) : (
    <SelectField {...props} onChange={onChange} />
  );
}

/** Name of a site from its id, which is returned until the sites are loaded. */
export function useSiteName(): (id: string) => string {
  const sites = useSites();
  return (id) => sites.data?.find((s) => s.id === id)?.name ?? id;
}
