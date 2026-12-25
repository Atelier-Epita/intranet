import { Button } from '@ui/base/buttons/button';
import { FilterLines } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ITEM_KINDS, ITEM_STATUSES, type ItemFilters } from '../../api/inventoryTypes';
import { useSession } from '../../app/SessionContext';
import { FilterBar } from '../../components/FilterBar';
import { CheckboxField } from '../../components/form/fields';
import { TextFilter } from '../../components/form/TextFilter';
import { Permissions } from '../../lib/permissions';
import { FilterSelect } from '../common/FilterSelect';
import { ProjectField } from '../common/ProjectField';
import { SiteField } from '../common/SiteField';
import { LocationSelect } from './LocationSelect';

export type Filters = Omit<ItemFilters, 'q'>;

/** Filters kept in the URL. */
export const FILTER_KEYS = [
  'site',
  'kind',
  'status',
  'category',
  'tag',
  'project',
  'low_stock',
  'include_deleted',
  'location',
] as const;

const MORE: (keyof Filters)[] = [
  'category',
  'tag',
  'project',
  'low_stock',
  'include_deleted',
  'location',
];

/** Narrowed search and site / kind / status filters, then more filters behind a toggle. */
export function InventoryFilters(props: {
  search: string;
  onSearch: (value: string) => void;
  filters: Filters;
  onFilters: (filters: Filters) => void;
  count?: number;
}) {
  const { search, onSearch, filters, onFilters, count } = props;
  const { t } = useTranslation();
  const { can } = useSession();
  const [more, setMore] = useState(() => MORE.some((k) => filters[k] !== undefined));
  const set = <K extends keyof Filters>(key: K, value: Filters[K] | '' | false) =>
    onFilters({ ...filters, [key]: value === '' || value === false ? undefined : value });
  const active = search !== '' || Object.values(filters).some((v) => v !== undefined);

  return (
    <>
      <FilterBar
        search={{
          value: search,
          onChange: onSearch,
          count,
          label: t('inventory.searchLabel'),
          placeholder: t('inventory.searchPlaceholder'),
        }}
        onReset={
          active
            ? () => {
                onSearch('');
                onFilters({});
              }
            : undefined
        }
        end={
          <Button
            color="secondary"
            size="sm"
            iconLeading={FilterLines}
            aria-expanded={more}
            onPress={() => setMore((m) => !m)}
          >
            {t('inventory.filters.more')}
          </Button>
        }
      >
        <SiteField
          allowAll
          value={filters.site ?? ''}
          onChange={(site) =>
            onFilters({ ...filters, site: site || undefined, location: undefined })
          }
        />
        <FilterSelect
          label={t('inventory.fields.kind')}
          value={filters.kind ?? ''}
          options={ITEM_KINDS.map((k) => ({ id: k, label: t(`inventory.kinds.${k}`) }))}
          onChange={(kind) => set('kind', kind as Filters['kind'])}
        />
        <FilterSelect
          label={t('inventory.fields.status')}
          value={filters.status ?? ''}
          options={ITEM_STATUSES.map((s) => ({ id: s, label: t(`inventory.statuses.${s}`) }))}
          onChange={(status) => set('status', status as Filters['status'])}
        />
      </FilterBar>
      {more && (
        <section
          aria-label={t('inventory.filters.more')}
          className="bg-secondary ring-secondary mb-4 flex flex-col gap-4 rounded-xl p-3 ring-1 sm:p-4"
          data-ui
        >
          <div className="flex flex-wrap items-end gap-3 [&>*]:w-full sm:[&>*]:w-48">
            <TextFilter
              label={t('inventory.filters.category')}
              value={filters.category ?? ''}
              onChange={(v) => set('category', v)}
            />
            <TextFilter
              label={t('inventory.filters.tag')}
              value={filters.tag ?? ''}
              onChange={(v) => set('tag', v)}
            />
            <ProjectField
              label={t('inventory.filters.project')}
              value={filters.project ?? ''}
              site={filters.site}
              onChange={(project) => set('project', project)}
            />
          </div>
          <div className="flex flex-wrap gap-x-6 gap-y-3">
            <CheckboxField
              label={t('inventory.filters.lowStock')}
              checked={filters.low_stock ?? false}
              onChange={(v) => set('low_stock', v)}
            />
            {can(Permissions.inventoryReadAll) && (
              <CheckboxField
                label={t('inventory.filters.includeDeleted')}
                checked={filters.include_deleted ?? false}
                onChange={(v) => set('include_deleted', v)}
              />
            )}
          </div>
          <LocationSelect
            key={filters.site ?? ''}
            site={filters.site}
            value={filters.location ?? ''}
            label={t('inventory.filters.location')}
            onChange={(location) => set('location', location)}
          />
        </section>
      )}
    </>
  );
}
