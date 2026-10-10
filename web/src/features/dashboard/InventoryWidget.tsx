import { useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { Package } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { listItems } from '../../api/inventory';
import { listIssues } from '../../api/inventoryOps';
import { useAdminMode } from '../../app/useAdminMode';
import { StatusBadge } from '../../components/StatusBadge';
import { inventoryKeys } from '../inventory/queries';
import { rowLink, Widget, WidgetList, WidgetRow } from './Widget';

/** Low-stock consumables and open issues (inventory readers). */
export function InventoryWidget() {
  const { t } = useTranslation();
  const [adminMode] = useAdminMode();
  const query = useQuery({
    queryKey: [...inventoryKeys.all, 'dashboard', adminMode],
    queryFn: async ({ signal }) => {
      const [low, issues] = await Promise.all([
        listItems({ low_stock: true, limit: 4 }, signal),
        listIssues({ status: 'open', limit: 4 }, signal),
      ]);
      return { low: low.items, issues: issues.items };
    },
  });
  return (
    <Widget
      title={t('dashboard.inventory.title')}
      icon={Package}
      more={{ to: '/app/inventory' }}
      query={query}
      empty={t('dashboard.inventory.empty')}
      isEmpty={(d) => d.low.length === 0 && d.issues.length === 0}
    >
      {(d) => (
        <WidgetList>
          {d.low.map((item) => (
            <WidgetRow
              key={`low-${item.id}`}
              title={
                <Link
                  to="/app/inventory"
                  search={{ panel: 'item', id: item.id }}
                  className={rowLink}
                >
                  {item.name}
                </Link>
              }
              aside={<StatusBadge tone="warning">{t('dashboard.inventory.lowStock')}</StatusBadge>}
            />
          ))}
          {d.issues.map((issue) => (
            <WidgetRow
              key={`issue-${issue.id}`}
              title={
                <Link
                  to="/app/inventory"
                  search={{ panel: 'item', id: issue.item_id, tab: 'issues' }}
                  className={rowLink}
                >
                  {issue.title}
                </Link>
              }
              aside={<StatusBadge tone="error">{t('dashboard.inventory.openIssues')}</StatusBadge>}
            />
          ))}
        </WidgetList>
      )}
    </Widget>
  );
}
