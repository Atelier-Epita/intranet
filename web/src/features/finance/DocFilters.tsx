import { type ReactNode, useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import type { DocumentFilters } from '../../api/financeTypes';
import { FilterBar } from '../../components/FilterBar';
import { SelectField } from '../../components/form/fields';
import { useDebouncedValue } from '../../lib/useDebouncedValue';
import { ProjectPicker } from '../projects/ProjectPicker';
import { PartyPicker } from './pickers';
import { ALL, SiteField, type StatusKind } from './ui';

export interface DocFiltersProps {
  kind: StatusKind;
  statuses: readonly string[];
  value: DocumentFilters;
  onChange: (filters: DocumentFilters) => void;
  /** Number of rows shown (announced by the search). */
  count?: number;
  /** Extra filters (invoice kind, overdue…). */
  children?: ReactNode;
}

/** Debounced search (sent once two characters are typed) reported to the list filters. */
export function useSearchFilter(onSearch: (q: string | undefined) => void) {
  const [text, setText] = useState('');
  const q = useDebouncedValue(text.trim(), 300);
  const effective = q.length >= 2 ? q : '';
  const report = useRef(onSearch);
  report.current = onSearch;
  const sent = useRef('');
  useEffect(() => {
    if (effective === sent.current) return;
    sent.current = effective;
    report.current(effective || undefined);
  }, [effective]);
  return { text, setText };
}

/** Search, status, site, customer and project filters of a quote / invoice list. */
export function DocFilters({ kind, statuses, value, onChange, count, children }: DocFiltersProps) {
  const { t } = useTranslation();
  const set = (patch: DocumentFilters) => onChange({ ...value, ...patch });
  const search = useSearchFilter((q) => set({ q }));
  const active = Object.values(value).some((v) => v !== undefined) || search.text !== '';
  return (
    <FilterBar
      search={{
        value: search.text,
        onChange: search.setText,
        label: t('finance.search'),
        placeholder: t('finance.searchDocuments'),
        count,
      }}
      onReset={
        active
          ? () => {
              search.setText('');
              onChange({});
            }
          : undefined
      }
    >
      <SelectField
        label={t('finance.fields.status')}
        value={value.status ?? ALL}
        onChange={(s) => set({ status: s === ALL ? undefined : s })}
        options={[
          { id: ALL, label: t('finance.all') },
          ...statuses.map((s) => ({
            id: s,
            label: t(`finance.statuses.${kind}.${s}` as 'finance.statuses.quote.draft'),
          })),
        ]}
      />
      <SiteField value={value.site ?? ''} onChange={(s) => set({ site: s || undefined })} withAll />
      <PartyPicker
        party="customers"
        label={t('finance.fields.customer')}
        value={value.customer ?? ''}
        onChange={(c) => set({ customer: c || undefined })}
      />
      <ProjectPicker
        label={t('finance.fields.project')}
        value={value.project ?? ''}
        onChange={(p) => set({ project: p || undefined })}
      />
      {children}
    </FilterBar>
  );
}
