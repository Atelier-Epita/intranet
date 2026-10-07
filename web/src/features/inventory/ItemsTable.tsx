import { Link } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import type { Item } from '../../api/inventoryTypes';
import { formatQuantity } from './queries';

export interface ItemsTableProps {
  items: Item[];
  /** Selection for bulk actions; omitted when the user may not run any. */
  selected?: Set<string>;
  onSelect: (selected: Set<string>) => void;
}

/** Status badge of an item (danger for out of service and lost). */
export function ItemStatusBadge({ status }: { status: Item['status'] }) {
  const { t } = useTranslation();
  const cls =
    status === 'disponible'
      ? 'badge badge-accent'
      : status === 'hors_service' || status === 'perdu'
        ? 'badge badge-danger'
        : 'badge';
  return <span className={cls}>{t(`inventory.statuses.${status}`)}</span>;
}

/** Items of the current page with optional selection checkboxes. */
export function ItemsTable({ items, selected, onSelect }: ItemsTableProps) {
  const { t, i18n } = useTranslation();
  if (items.length === 0) return <p className="muted">{t('inventory.empty')}</p>;

  const allSelected = selected ? items.every((i) => selected.has(i.id)) : false;
  function toggle(id: string) {
    const next = new Set(selected);
    if (next.has(id)) next.delete(id);
    else next.add(id);
    onSelect(next);
  }
  function toggleAll() {
    const next = new Set(selected);
    for (const i of items) {
      if (allSelected) next.delete(i.id);
      else next.add(i.id);
    }
    onSelect(next);
  }

  return (
    <div className="table-wrap">
      <table className="table">
        <caption className="visually-hidden">{t('inventory.title')}</caption>
        <thead>
          <tr>
            {selected && (
              <th scope="col">
                <input
                  type="checkbox"
                  aria-label={t('inventory.selectPage')}
                  checked={allSelected}
                  onChange={toggleAll}
                />
              </th>
            )}
            <th scope="col">{t('inventory.fields.name')}</th>
            <th scope="col">{t('inventory.fields.code')}</th>
            <th scope="col">{t('inventory.fields.kind')}</th>
            <th scope="col">{t('inventory.fields.status')}</th>
            <th scope="col">{t('inventory.fields.site')}</th>
            <th scope="col">{t('inventory.fields.quantity')}</th>
          </tr>
        </thead>
        <tbody>
          {items.map((item) => (
            <tr key={item.id}>
              {selected && (
                <td>
                  <input
                    type="checkbox"
                    aria-label={t('inventory.select', { name: item.name })}
                    checked={selected.has(item.id)}
                    onChange={() => toggle(item.id)}
                  />
                </td>
              )}
              <td>
                <Link to="/app/inventaire/$itemId" params={{ itemId: item.id }}>
                  {item.name}
                </Link>{' '}
                {item.deleted_at && (
                  <span className="badge badge-danger">{t('inventory.deleted')}</span>
                )}
                {item.low_stock && <span className="badge">{t('inventory.lowStock')}</span>}
              </td>
              <td>
                <code>{item.short_code}</code>
              </td>
              <td>{t(`inventory.kinds.${item.kind}`)}</td>
              <td>
                <ItemStatusBadge status={item.status} />
              </td>
              <td>{item.site_id}</td>
              <td>
                {item.kind === 'consumable'
                  ? formatQuantity(
                      item.quantity,
                      t(`inventory.units.${item.unit ?? 'piece'}`),
                      i18n.language,
                    )
                  : '—'}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
