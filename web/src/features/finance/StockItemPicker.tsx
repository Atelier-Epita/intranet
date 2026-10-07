import { useQuery } from '@tanstack/react-query';
import { useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { getItem, listItems } from '../../api/inventory';
import { useDebouncedValue } from '../../lib/useDebouncedValue';

export interface StockItemPickerProps {
  /** Selected item ('' when the line is not linked to the inventory). */
  value: string;
  onChange: (id: string, name?: string, unit?: string) => void;
  site?: string;
  /** Line number, for the accessible name. */
  line: number;
}

/** Optional link of a purchase line to an inventory consumable (stock added on receipt). */
export function StockItemPicker({ value, onChange, site, line }: StockItemPickerProps) {
  const { t } = useTranslation();
  const id = useId();
  const [search, setSearch] = useState('');
  const q = useDebouncedValue(search.trim(), 300);
  const results = useQuery({
    queryKey: ['inventory', 'list', 'finance-picker', q, site],
    queryFn: ({ signal }) => listItems({ q, site, kind: 'consumable', limit: 8 }, signal),
    enabled: q.length >= 2,
  });
  const linked = useQuery({
    queryKey: ['inventory', 'detail', value],
    queryFn: ({ signal }) => getItem(value, signal),
    enabled: Boolean(value),
    retry: false,
    staleTime: 5 * 60_000,
  });
  if (value) {
    return (
      <span className="actions">
        <span>{linked.data?.name ?? value}</span>
        <button
          type="button"
          className="button button-small"
          aria-label={t('finance.purchases.unlinkItem', { n: line })}
          onClick={() => onChange('')}
        >
          ×
        </button>
      </span>
    );
  }
  return (
    <div>
      <label htmlFor={id} className="visually-hidden">
        {t('finance.purchases.itemSearch', { n: line })}
      </label>
      <input
        id={id}
        type="search"
        className="input"
        autoComplete="off"
        placeholder={t('finance.purchases.itemPlaceholder')}
        value={search}
        onChange={(e) => setSearch(e.target.value)}
      />
      {q.length >= 2 && (
        <ul className="list-plain" aria-label={t('finance.purchases.itemResults')}>
          {(results.data?.items ?? []).map((item) => (
            <li key={item.id}>
              <button
                type="button"
                className="button button-small"
                onClick={() => {
                  setSearch('');
                  onChange(item.id, item.name, item.unit);
                }}
              >
                {item.name} <span className="muted hint">{item.short_code}</span>
              </button>
            </li>
          ))}
          {results.isSuccess && results.data.items.length === 0 && (
            <li className="muted">{t('finance.parties.picker.none')}</li>
          )}
        </ul>
      )}
    </div>
  );
}
