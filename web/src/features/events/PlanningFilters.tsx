import { useTranslation } from 'react-i18next';
import { FilterBar } from '../../components/FilterBar';
import { ToggleField } from '../../components/form/fields';
import { SiteField } from '../common/SiteField';
import { ProjectPicker } from '../projects/ProjectPicker';
import type { PlanningSearch } from './PlanningPage';

export interface PlanningFiltersProps {
  search: PlanningSearch;
  onChange: (next: Partial<PlanningSearch>) => void;
}

/** Site, project and "my events" filters of the planning. */
export function PlanningFilters({ search, onChange }: PlanningFiltersProps) {
  const { t } = useTranslation();
  const active = Boolean(search.site || search.project || search.mine);
  return (
    <FilterBar
      onReset={
        active
          ? () => onChange({ site: undefined, project: undefined, mine: undefined })
          : undefined
      }
    >
      <SiteField
        allowAll={t('ui.filters.allSites')}
        value={search.site ?? ''}
        onChange={(site) => onChange({ site: site || undefined })}
      />
      <ProjectPicker
        label={t('eventsApp.filters.project')}
        className="sm:w-64!"
        value={search.project ?? ''}
        site={search.site}
        onChange={(project) => onChange({ project: project || undefined })}
      />
      <div className="flex min-h-10 items-center sm:w-auto!">
        <ToggleField
          label={t('eventsApp.filters.mine')}
          checked={search.mine ?? false}
          onChange={(mine) => onChange({ mine: mine || undefined })}
        />
      </div>
    </FilterBar>
  );
}
