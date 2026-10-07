import { useId } from 'react';
import { useTranslation } from 'react-i18next';
import { type ItemFilters as Filters, ITEM_KINDS, ITEM_STATUSES } from '../../api/inventoryTypes';
import { useSession } from '../../app/SessionContext';
import { NarrowSearch } from '../../components/NarrowSearch';
import { Permissions } from '../../lib/permissions';
import { useSites } from '../members/queries';
import { ProjectPicker } from '../projects/ProjectPicker';
import { LocationSelect } from './LocationSelect';

type F = Omit<Filters, 'q'>;

export interface ItemFiltersProps {
  search: string;
  onSearch: (value: string) => void;
  filters: F;
  onFilters: (filters: F) => void;
  count?: number;
}

/** Narrowed search and site / location subtree / kind / status / category / tag / project filters. */
export function ItemFilters({ search, onSearch, filters, onFilters, count }: ItemFiltersProps) {
  const { t } = useTranslation();
  const { can } = useSession();
  const sites = useSites();
  const id = useId();
  const set = <K extends keyof F>(key: K, value: F[K] | '') =>
    onFilters({ ...filters, [key]: value === '' || value === false ? undefined : value });

  return (
    <div>
      <div className="toolbar">
        <NarrowSearch
          value={search}
          onChange={onSearch}
          count={count}
          label={t('inventory.searchLabel')}
          placeholder={t('inventory.searchPlaceholder')}
        />
        <div className="field">
          <label htmlFor={`${id}-site`}>{t('inventory.fields.site')}</label>
          <select
            id={`${id}-site`}
            className="input"
            value={filters.site ?? ''}
            onChange={(e) =>
              onFilters({ ...filters, site: e.target.value || undefined, location: undefined })
            }
          >
            <option value="">{t('inventory.filters.all')}</option>
            {sites.data?.map((s) => (
              <option key={s.id} value={s.id}>
                {s.name}
              </option>
            ))}
          </select>
        </div>
        <div className="field">
          <label htmlFor={`${id}-kind`}>{t('inventory.fields.kind')}</label>
          <select
            id={`${id}-kind`}
            className="input"
            value={filters.kind ?? ''}
            onChange={(e) => set('kind', e.target.value as F['kind'])}
          >
            <option value="">{t('inventory.filters.all')}</option>
            {ITEM_KINDS.map((k) => (
              <option key={k} value={k}>
                {t(`inventory.kinds.${k}`)}
              </option>
            ))}
          </select>
        </div>
        <div className="field">
          <label htmlFor={`${id}-status`}>{t('inventory.fields.status')}</label>
          <select
            id={`${id}-status`}
            className="input"
            value={filters.status ?? ''}
            onChange={(e) => set('status', e.target.value as F['status'])}
          >
            <option value="">{t('inventory.filters.all')}</option>
            {ITEM_STATUSES.map((s) => (
              <option key={s} value={s}>
                {t(`inventory.statuses.${s}`)}
              </option>
            ))}
          </select>
        </div>
      </div>
      <details className="filters-more">
        <summary>{t('inventory.filters.more')}</summary>
        <div className="toolbar">
          {(['category', 'tag'] as const).map((key) => (
            <div className="field" key={key}>
              <label htmlFor={`${id}-${key}`}>{t(`inventory.filters.${key}`)}</label>
              <input
                id={`${id}-${key}`}
                className="input"
                value={filters[key] ?? ''}
                onChange={(e) => set(key, e.target.value.trim())}
              />
            </div>
          ))}
          <div className="field">
            <label htmlFor={`${id}-project`}>{t('inventory.filters.project')}</label>
            <ProjectPicker
              id={`${id}-project`}
              value={filters.project ?? ''}
              site={filters.site}
              onChange={(project) => set('project', project)}
            />
          </div>
          <label>
            <input
              type="checkbox"
              checked={filters.low_stock ?? false}
              onChange={(e) => set('low_stock', e.target.checked)}
            />{' '}
            {t('inventory.filters.lowStock')}
          </label>
          {can(Permissions.inventoryReadAll) && (
            <label>
              <input
                type="checkbox"
                checked={filters.include_deleted ?? false}
                onChange={(e) => set('include_deleted', e.target.checked)}
              />{' '}
              {t('inventory.filters.includeDeleted')}
            </label>
          )}
        </div>
        <LocationSelect
          key={filters.site ?? ''}
          site={filters.site}
          value={filters.location ?? ''}
          label={t('inventory.filters.location')}
          onChange={(location) => set('location', location)}
        />
      </details>
    </div>
  );
}
