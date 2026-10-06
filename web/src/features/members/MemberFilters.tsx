import { useId } from 'react';
import { useTranslation } from 'react-i18next';
import { type MemberFilters as Filters, POLES } from '../../api/memberTypes';
import { NarrowSearch } from '../../components/NarrowSearch';
import { statusLabel, useSites, useStatuses } from './queries';

export interface MemberFiltersProps {
  search: string;
  onSearch: (value: string) => void;
  filters: Omit<Filters, 'q'>;
  onFilters: (filters: Omit<Filters, 'q'>) => void;
  count?: number;
}

/** Narrowed search (debounced by the caller) and status / pole / site filters. */
export function MemberFilters({ search, onSearch, filters, onFilters, count }: MemberFiltersProps) {
  const { t, i18n } = useTranslation();
  const statuses = useStatuses();
  const sites = useSites();
  const id = useId();
  const set = (key: keyof Filters) => (value: string) =>
    onFilters({ ...filters, [key]: value || undefined });

  return (
    <div className="toolbar">
      <NarrowSearch
        value={search}
        onChange={onSearch}
        count={count}
        label={t('members.searchLabel')}
        placeholder={t('members.searchPlaceholder')}
      />
      <div className="field">
        <label htmlFor={`${id}-status`}>{t('members.fields.status')}</label>
        <select
          id={`${id}-status`}
          className="input"
          value={filters.status ?? ''}
          onChange={(e) => set('status')(e.target.value)}
        >
          <option value="">{t('members.filters.all')}</option>
          {statuses.data?.map((s) => (
            <option key={s.key} value={s.key}>
              {statusLabel(statuses.data, s.key, i18n.language)}
            </option>
          ))}
        </select>
      </div>
      <div className="field">
        <label htmlFor={`${id}-pole`}>{t('members.fields.pole')}</label>
        <select
          id={`${id}-pole`}
          className="input"
          value={filters.pole ?? ''}
          onChange={(e) => set('pole')(e.target.value)}
        >
          <option value="">{t('members.filters.all')}</option>
          {POLES.map((p) => (
            <option key={p} value={p}>
              {t(`members.poles.${p}`)}
            </option>
          ))}
        </select>
      </div>
      <div className="field">
        <label htmlFor={`${id}-site`}>{t('members.fields.site')}</label>
        <select
          id={`${id}-site`}
          className="input"
          value={filters.site ?? ''}
          onChange={(e) => set('site')(e.target.value)}
        >
          <option value="">{t('members.filters.all')}</option>
          {sites.data?.map((s) => (
            <option key={s.id} value={s.id}>
              {s.name}
            </option>
          ))}
        </select>
      </div>
    </div>
  );
}
