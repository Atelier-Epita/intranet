import { Link } from '@tanstack/react-router';
import { Button } from '@ui/base/buttons/button';
import { ChevronRight, List } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { listItems } from '../../api/inventory';
import type { Item, LocationDetail } from '../../api/inventoryTypes';
import { QueryState } from '../../app/QueryState';
import { ActionBar } from '../../components/ActionBar';
import { EmptyState } from '../../components/EmptyState';
import { RouteModal } from '../../components/overlay/RouteModal';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { Pagination } from '../../components/Pagination';
import { PanelSection } from '../../components/PanelSection';
import { StatusBadge } from '../../components/StatusBadge';
import { Tabs, tabPanelProps } from '../../components/Tabs';
import { usePagedList } from '../../lib/usePagedList';
import { useSearchParam } from '../../lib/useSearchParam';
import { ItemStatusBadge } from './ItemStatusBadge';
import { LocationLabelTab } from './LabelTab';
import {
  formatQuantity,
  InventoryOverlays,
  inventoryKeys,
  itemPanelSearch,
  locationPanelSearch,
  useLocation,
  useLocationChildren,
  useLocationsUnder,
  useLocationTypes,
} from './queries';

const TABS = ['content', 'label'] as const;
const LIST =
  'divide-y divide-secondary overflow-hidden rounded-xl bg-primary ring-1 ring-secondary';
const ROW =
  'flex min-h-14 items-center gap-3 px-4 py-3 outline-focus-ring hover:bg-primary_hover focus-visible:outline-2 focus-visible:outline-offset-[-2px]';

function useLocationPanel() {
  return useRouteOverlay(InventoryOverlays.location, { param: 'panel', keys: ['tab'] });
}

function PanelTitle() {
  const { t } = useTranslation();
  const location = useLocation(useLocationPanel().id);
  return <>{location.data?.name ?? t('inventory.locations.one')}</>;
}

function PanelMeta() {
  const location = useLocation(useLocationPanel().id).data;
  const types = useLocationTypes(location?.site_id);
  if (!location) return null;
  return (
    <span className="flex flex-wrap items-center gap-2">
      <code>{location.short_code}</code>
      <span aria-hidden="true">·</span>
      <span>{types.data?.find((type) => type.key === location.type)?.name ?? location.type}</span>
      <span aria-hidden="true">·</span>
      <span>{location.site_id}</span>
    </span>
  );
}

/**
 * Location details (`?panel=location&id=…`), opened by scanning its label: the items stored there,
 * wherever they are now, its sub-locations and its label.
 */
export function LocationDetails() {
  return (
    <RouteModal
      name={InventoryOverlays.location}
      param="panel"
      keys={['tab']}
      size="lg"
      title={<PanelTitle />}
      description={<PanelMeta />}
    >
      {({ id }) => (id ? <LocationPanel key={id} id={id} /> : null)}
    </RouteModal>
  );
}

function LocationPanel({ id }: { id: string }) {
  const { t } = useTranslation();
  const query = useLocation(id);
  const [tab, setTab] = useSearchParam('tab');
  const active = TABS.find((key) => key === tab) ?? 'content';
  return (
    <QueryState query={query} lines={8}>
      {(location) => (
        <div className="flex flex-col gap-4">
          <ActionBar>
            <Button
              size="sm"
              color="secondary"
              iconLeading={List}
              href={`/app/inventory?site=${encodeURIComponent(location.site_id)}&location=${encodeURIComponent(id)}`}
            >
              {t('inventory.locations.showList')}
            </Button>
          </ActionBar>
          <div>
            <Tabs
              label={t('inventory.locations.tabs.list')}
              idPrefix="location"
              tabs={TABS.map((key) => ({ key, label: t(`inventory.locations.tabs.${key}`) }))}
              value={active}
              onChange={(next) => setTab(next === 'content' ? undefined : next)}
            />
            <div {...tabPanelProps('location', active)} className="outline-none">
              {active === 'content' && <Content location={location} />}
              {active === 'label' && <LocationLabelTab location={location} />}
            </div>
          </div>
        </div>
      )}
    </QueryState>
  );
}

function Content({ location }: { location: LocationDetail }) {
  const { t } = useTranslation();
  const children = useLocationChildren(location.site_id, location.id);
  const ancestors = location.ancestors ?? [];
  return (
    <div className="flex flex-col gap-6">
      {ancestors.length > 0 && (
        <nav aria-label={t('inventory.locations.breadcrumb')}>
          <ol className="flex flex-wrap items-center gap-1 text-sm">
            {ancestors.map((node) => (
              <li key={node.id} className="flex min-w-0 items-center gap-1">
                <Link
                  to="/app/inventory"
                  search={locationPanelSearch(node.id)}
                  className="truncate font-medium text-brand-secondary hover:underline"
                >
                  {node.name}
                </Link>
                <ChevronRight className="size-4 shrink-0 text-fg-quaternary" aria-hidden="true" />
              </li>
            ))}
            <li className="truncate text-tertiary" aria-current="location">
              {location.name}
            </li>
          </ol>
        </nav>
      )}
      {location.description && (
        <p className="whitespace-pre-line text-secondary">{location.description}</p>
      )}
      <StoredItems location={location} />
      {(children.data ?? []).length > 0 && (
        <PanelSection title={t('inventory.locations.inside')}>
          <ul className={LIST}>
            {children.data?.map((child) => (
              <li key={child.id}>
                <Link to="/app/inventory" search={locationPanelSearch(child.id)} className={ROW}>
                  <span className="min-w-0 flex-1 truncate font-medium text-primary">
                    {child.name}
                  </span>
                  <ChevronRight className="size-5 shrink-0 text-fg-quaternary" aria-hidden="true" />
                </Link>
              </li>
            ))}
          </ul>
        </PanelSection>
      )}
    </div>
  );
}

/** Items whose place is this location or one inside it, the ones currently out included. */
function StoredItems({ location }: { location: LocationDetail }) {
  const { t } = useTranslation();
  const { query, pagination } = usePagedList(
    [...inventoryKeys.lists(), 'stored'],
    { location: location.id },
    listItems,
  );
  const under = useLocationsUnder(location.id);
  const place = (item: Item) =>
    item.location_id === location.id
      ? undefined
      : under.data?.find((node) => node.id === item.location_id)?.name;
  return (
    <PanelSection title={t('inventory.locations.stored')}>
      <p className="text-sm text-tertiary">{t('inventory.locations.storedHint')}</p>
      <QueryState query={query} lines={4}>
        {({ items }) =>
          items.length === 0 ? (
            <EmptyState compact title={t('inventory.locations.storedNone')} />
          ) : (
            <ul className={LIST} aria-label={t('inventory.locations.stored')}>
              {items.map((item) => (
                <li key={item.id}>
                  <StoredItem item={item} place={place(item)} />
                </li>
              ))}
            </ul>
          )
        }
      </QueryState>
      <Pagination {...pagination} />
    </PanelSection>
  );
}

function StoredItem({ item, place }: { item: Item; place: string | undefined }) {
  const { t, i18n } = useTranslation();
  const details = [
    item.short_code,
    item.kind === 'consumable' &&
      formatQuantity(item.quantity, t(`inventory.units.${item.unit ?? 'piece'}`), i18n.language),
    place,
  ].filter(Boolean);
  return (
    <Link to="/app/inventory" search={itemPanelSearch(item.id)} className={ROW}>
      <span className="flex min-w-0 flex-1 flex-col">
        <span className="break-words font-medium text-primary">{item.name}</span>
        <span className="break-words text-sm text-tertiary">{details.join(' · ')}</span>
      </span>
      <span className="flex shrink-0 @md:flex-row flex-col items-end gap-1">
        {item.low_stock && <StatusBadge tone="warning">{t('inventory.lowStock')}</StatusBadge>}
        <ItemStatusBadge status={item.status} />
      </span>
    </Link>
  );
}
