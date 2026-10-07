import { useId } from 'react';
import { useTranslation } from 'react-i18next';
import type { DocumentFilters } from '../../api/financeTypes';
import { ProjectPicker } from '../projects/ProjectPicker';
import { SiteSelect, type StatusKind } from './common';
import { PartyPicker } from './PartyPicker';
import { SearchInput } from './SearchInput';

export interface DocFiltersProps {
  kind: StatusKind;
  statuses: readonly string[];
  value: DocumentFilters;
  onChange: (filters: DocumentFilters) => void;
  /** Hides the project filter (project-scoped lists). */
  hideProject?: boolean;
}

/** Search, status, site, customer and project filters of a document list. */
export function DocFilters({ kind, statuses, value, onChange, hideProject }: DocFiltersProps) {
  const { t } = useTranslation();
  const id = useId();
  const set = (patch: DocumentFilters) => onChange({ ...value, ...patch });
  return (
    <div className="toolbar">
      <SearchInput onSearch={(q) => set({ q })} />
      <div className="field">
        <label htmlFor={`${id}-status`}>{t('finance.fields.status')}</label>
        <select
          id={`${id}-status`}
          className="input"
          value={value.status ?? ''}
          onChange={(e) => set({ status: e.target.value || undefined })}
        >
          <option value="">{t('finance.all')}</option>
          {statuses.map((s) => (
            <option key={s} value={s}>
              {t(`finance.statuses.${kind}.${s}` as 'finance.statuses.quote.brouillon')}
            </option>
          ))}
        </select>
      </div>
      <SiteSelect
        value={value.site ?? ''}
        onChange={(s) => set({ site: s || undefined })}
        emptyLabel={t('finance.all')}
      />
      <div className="field">
        <label htmlFor={`${id}-customer`}>{t('finance.fields.customer')}</label>
        <PartyPicker
          id={`${id}-customer`}
          party="customers"
          value={value.customer ?? ''}
          onChange={(c) => set({ customer: c || undefined })}
        />
      </div>
      {!hideProject && (
        <div className="field">
          <label htmlFor={`${id}-project`}>{t('finance.fields.project')}</label>
          <ProjectPicker
            id={`${id}-project`}
            value={value.project ?? ''}
            onChange={(p) => set({ project: p || undefined })}
          />
        </div>
      )}
    </div>
  );
}
