import { useTranslation } from 'react-i18next';
import type { Site } from '../../api/types';
import { FilterBar } from '../../components/FilterBar';
import { SelectField, ToggleField } from '../../components/form/fields';
import { ProjectPicker } from '../projects/ProjectPicker';
import type { PlanningSearch } from './PlanningPage';

export interface PlanningFiltersProps {
  search: PlanningSearch;
  onChange: (next: Partial<PlanningSearch>) => void;
  sites?: Site[];
}

const ALL = 'all';

/** Site, project and "my events" filters of the planning. */
export function PlanningFilters({ search, onChange, sites }: PlanningFiltersProps) {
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
      <SelectField
        label={t('eventsApp.fields.site')}
        value={search.site ?? ALL}
        onChange={(site) => onChange({ site: site && site !== ALL ? site : undefined })}
        options={[
          { id: ALL, label: t('eventsApp.filters.allSites') },
          ...(sites ?? []).map((s) => ({ id: s.id, label: s.name })),
        ]}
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
