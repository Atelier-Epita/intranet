import { useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import type { Site } from '../../api/types';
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
  const [project, setProject] = useState(search.project ?? '');
  const applyProject = () => onChange({ project: project.trim() || undefined });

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
      <form
        className="field"
        onSubmit={(e) => {
          e.preventDefault();
          applyProject();
        }}
      >
        <label htmlFor={`${id}-project`}>{t('eventsApp.filters.project')}</label>
        <input
          id={`${id}-project`}
          className="input"
          value={project}
          spellCheck={false}
          onChange={(e) => setProject(e.target.value)}
          onBlur={applyProject}
        />
      </form>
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
