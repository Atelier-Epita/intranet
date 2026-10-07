import { useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import { getItem } from '../../api/inventory';
import type { Item } from '../../api/inventoryTypes';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { Tabs, tabPanelProps } from '../../components/Tabs';
import { formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { IssuesTab } from './IssuesTab';
import { ItemHistoryTab } from './ItemHistoryTab';
import { ItemOverview } from './ItemOverview';
import { ItemStatusBadge } from './ItemsTable';
import { MaintenanceTab } from './MaintenanceTab';
import { inventoryKeys } from './queries';
import { StockTab } from './StockTab';

export const ITEM_TABS = ['apercu', 'stock', 'maintenance', 'incidents', 'historique'] as const;
export type ItemTab = (typeof ITEM_TABS)[number];

export interface ItemDetailPageProps {
  itemId: string;
  tab: ItemTab;
  onTab: (tab: ItemTab) => void;
}

/** Item detail: overview, stock (consumables), maintenance, issues and history tabs. */
export function ItemDetailPage({ itemId, tab, onTab }: ItemDetailPageProps) {
  const { t } = useTranslation();
  const query = useQuery({
    queryKey: inventoryKeys.item(itemId),
    queryFn: ({ signal }) => getItem(itemId, signal),
  });
  return (
    <section aria-labelledby="item-title">
      <p>
        <Link to="/app/inventaire">{t('inventory.backToList')}</Link>
      </p>
      <QueryState query={query} lines={8}>
        {(item) => {
          const tabs = ITEM_TABS.filter((k) => k !== 'stock' || item.kind === 'consumable');
          const active = tabs.includes(tab) ? tab : 'apercu';
          return (
            <>
              <ItemHeader item={item} />
              <Tabs
                label={t('inventory.tabs.label')}
                idPrefix="item"
                tabs={tabs.map((key) => ({ key, label: t(`inventory.tabs.${key}`) }))}
                value={active}
                onChange={onTab}
              />
              <div {...tabPanelProps('item', active)}>
                {active === 'apercu' && <ItemOverview item={item} />}
                {active === 'stock' && <StockTab item={item} />}
                {active === 'maintenance' && <MaintenanceTab item={item} />}
                {active === 'incidents' && <IssuesTab item={item} />}
                {active === 'historique' && <ItemHistoryTab itemId={item.id} />}
              </div>
            </>
          );
        }}
      </QueryState>
    </section>
  );
}

function ItemHeader({ item }: { item: Item }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  return (
    <div className="page-header">
      <div>
        <h1 id="item-title">{item.name}</h1>
        <p className="muted">
          <code>{item.short_code}</code> · {t(`inventory.kinds.${item.kind}`)}{' '}
          <ItemStatusBadge status={item.status} />
        </p>
      </div>
      {can(Permissions.inventoryUpdate) && !item.deleted_at && (
        <Link to="/app/inventaire/$itemId/modifier" params={{ itemId: item.id }} className="button">
          {t('common.edit')}
        </Link>
      )}
      {item.deleted_at && (
        <p className="warning" role="status">
          {t('inventory.deletedUntil', { date: formatDateTime(item.purge_at, i18n.language) })}
        </p>
      )}
    </div>
  );
}
