import { useTranslation } from 'react-i18next';
import type { Item } from '../../api/inventoryTypes';
import { QueryState } from '../../app/QueryState';
import { Notice } from '../../components/Notice';
import { RouteSlideout } from '../../components/overlay/RouteModal';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { Tabs, tabPanelProps } from '../../components/Tabs';
import { formatDateTime } from '../../lib/dates';
import { useSearchParam } from '../../lib/useSearchParam';
import { IssuesTab } from './IssuesTab';
import { ItemActions } from './ItemActions';
import { ItemHistoryTab } from './ItemHistoryTab';
import { ItemOverview } from './ItemOverview';
import { ItemStatusBadge } from './ItemStatusBadge';
import { LabelTab } from './LabelTab';
import { MaintenanceTab } from './MaintenanceTab';
import { InventoryOverlays, useItem } from './queries';
import { StockTab } from './StockTab';

export const ITEM_TABS = [
  'overview',
  'stock',
  'maintenance',
  'issues',
  'history',
  'label',
] as const;
export type ItemTab = (typeof ITEM_TABS)[number];

function useItemPanel() {
  return useRouteOverlay(InventoryOverlays.item, { param: 'panel', keys: ['tab'] });
}

function PanelTitle() {
  const { t } = useTranslation();
  const item = useItem(useItemPanel().id);
  return <>{item.data?.name ?? t('inventory.itemTitle')}</>;
}

function PanelMeta() {
  const { t } = useTranslation();
  const item = useItem(useItemPanel().id).data;
  if (!item) return null;
  return (
    <span className="flex flex-wrap items-center gap-2">
      <code>{item.short_code}</code>
      <span aria-hidden="true">·</span>
      <span>{t(`inventory.kinds.${item.kind}`)}</span>
      <ItemStatusBadge status={item.status} />
    </span>
  );
}

/**
 * Item slide-out (`?panel=item&id=…&tab=…`): actions, then overview, stock (consumables),
 * maintenance, issues, history and label tabs.
 */
export function ItemSlideout() {
  return (
    <RouteSlideout
      name={InventoryOverlays.item}
      keys={['tab']}
      size="lg"
      bodyClassName="max-sm:pb-24"
      title={<PanelTitle />}
      description={<PanelMeta />}
    >
      {({ id, close }) => (id ? <ItemPanel id={id} onPurged={close} /> : null)}
    </RouteSlideout>
  );
}

function ItemPanel({ id, onPurged }: { id: string; onPurged: () => void }) {
  const query = useItem(id);
  return (
    <QueryState query={query} lines={8}>
      {(item) => <ItemBody item={item} onPurged={onPurged} />}
    </QueryState>
  );
}

function ItemBody({ item, onPurged }: { item: Item; onPurged: () => void }) {
  const { t, i18n } = useTranslation();
  const [tab, setTab] = useSearchParam('tab');
  const tabs = ITEM_TABS.filter((k) => k !== 'stock' || item.kind === 'consumable');
  const active = tabs.find((k) => k === tab) ?? 'overview';
  return (
    <div className="flex flex-col gap-4">
      <ItemActions item={item} onPurged={onPurged} />
      {item.deleted_at && (
        <Notice tone="warning" role="status">
          {t('inventory.deletedUntil', { date: formatDateTime(item.purge_at, i18n.language) })}
        </Notice>
      )}
      <div>
        <Tabs
          label={t('inventory.tabs.list')}
          idPrefix="item"
          tabs={tabs.map((key) => ({ key, label: t(`inventory.tabs.${key}`) }))}
          value={active}
          onChange={(next) => setTab(next === 'overview' ? undefined : next)}
        />
        <div {...tabPanelProps('item', active)} className="outline-none">
          {active === 'overview' && <ItemOverview item={item} />}
          {active === 'stock' && <StockTab item={item} />}
          {active === 'maintenance' && <MaintenanceTab item={item} />}
          {active === 'issues' && <IssuesTab item={item} />}
          {active === 'history' && <ItemHistoryTab itemId={item.id} />}
          {active === 'label' && <LabelTab item={item} />}
        </div>
      </div>
    </div>
  );
}
