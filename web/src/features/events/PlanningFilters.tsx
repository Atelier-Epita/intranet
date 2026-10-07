import { useId } from 'react';
import { useTranslation } from 'react-i18next';
import type { Site } from '../../api/types';
import { ProjectPicker } from '../projects/ProjectPicker';
import type { PlanningSearch } from './PlanningPage';

export interface PlanningFiltersProps {
  search: PlanningSearch;
  onChange: (next: Partial<PlanningSearch>) => void;
  sites?: Site[];
}

/** Site, project and "my events" filters of the planning. */
export function PlanningFilters({ search, onChange, sites }: PlanningFiltersProps) {
  const { t } = useTranslation();
  const id = useId();

  return (
    <div className="toolbar">
      <div className="field">
        <label htmlFor={`${id}-site`}>{t('eventsApp.fields.site')}</label>
        <select
          id={`${id}-site`}
          className="input"
          value={search.site ?? ''}
          onChange={(e) => onChange({ site: e.target.value || undefined })}
        >
          <option value="">{t('eventsApp.filters.allSites')}</option>
          {sites?.map((s) => (
            <option key={s.id} value={s.id}>
              {s.name}
            </option>
          ))}
        </select>
      </div>
      <div className="field">
        <label htmlFor={`${id}-project`}>{t('eventsApp.filters.project')}</label>
        <ProjectPicker
          id={`${id}-project`}
          value={search.project ?? ''}
          site={search.site}
          onChange={(project) => onChange({ project: project || undefined })}
        />
      </div>
      <label>
        <input
          type="checkbox"
          checked={search.mine ?? false}
          onChange={(e) => onChange({ mine: e.target.checked || undefined })}
        />{' '}
        {t('eventsApp.filters.mine')}
      </label>
    </div>
  );
}
