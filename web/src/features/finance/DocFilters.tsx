import type { ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import type { DocumentFilters } from '../../api/financeTypes';
import { FilterBar } from '../../components/FilterBar';
import type { useUrlSearch } from '../../lib/useUrlFilters';
import { FilterSelect } from '../common/FilterSelect';
import { SiteField } from '../common/SiteField';
import { ProjectPicker } from '../projects/ProjectPicker';
import { PartyPicker } from './pickers';
import type { StatusKind } from './ui';

export interface StatusFilterProps {
  kind: StatusKind;
  statuses: readonly string[];
  value: string;
  onChange: (status: string) => void;
}

/** Status filter of a document list. */
export function StatusFilter({ kind, statuses, ...props }: StatusFilterProps) {
  const { t } = useTranslation();
  return (
    <FilterSelect
      {...props}
      label={t('finance.fields.status')}
      options={statuses.map((s) => ({
        id: s,
        label: t(`finance.statuses.${kind}.${s}` as 'finance.statuses.quote.draft'),
      }))}
    />
  );
}

/** Filters of the quote and invoice lists kept in the URL. */
export const DOC_FILTER_KEYS = [
  'status',
  'site',
  'customer',
  'project',
  'kind',
  'transmission',
  'overdue',
] as const;

export interface DocFiltersProps {
  kind: StatusKind;
  statuses: readonly string[];
  search: ReturnType<typeof useUrlSearch>;
  value: DocumentFilters;
  onChange: (filters: DocumentFilters) => void;
  /** Number of rows shown (announced by the search). */
  count?: number;
  /** Extra filters (invoice kind, overdue…). */
  children?: ReactNode;
}

/** Search, status, site, customer and project filters of a quote / invoice list. */
export function DocFilters(props: DocFiltersProps) {
  const { kind, statuses, search, value, onChange, count, children } = props;
  const { t } = useTranslation();
  const set = (patch: DocumentFilters) => onChange({ ...value, ...patch });
  const reset = () => {
    search.setText('');
    onChange({});
  };
  return (
    <FilterBar
      search={{
        value: search.text,
        onChange: search.setText,
        label: t('finance.search'),
        placeholder: t('finance.searchDocuments'),
        count,
      }}
      onReset={search.text || Object.values(value).some(Boolean) ? reset : undefined}
    >
      <StatusFilter
        kind={kind}
        statuses={statuses}
        value={value.status ?? ''}
        onChange={(status) => set({ status })}
      />
      <SiteField
        value={value.site ?? ''}
        onChange={(site) => set({ site })}
        allowAll={t('ui.filters.allSites')}
      />
      <PartyPicker
        party="customers"
        label={t('finance.fields.customer')}
        value={value.customer ?? ''}
        onChange={(customer) => set({ customer })}
      />
      <ProjectPicker
        label={t('finance.fields.project')}
        value={value.project ?? ''}
        onChange={(project) => set({ project })}
      />
      {children}
    </FilterBar>
  );
}
