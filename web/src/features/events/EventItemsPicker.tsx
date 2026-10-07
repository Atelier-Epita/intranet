import { useQuery } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listItems } from '../../api/inventory';
import { useSession } from '../../app/SessionContext';
import { NarrowSearch } from '../../components/NarrowSearch';
import { Permissions } from '../../lib/permissions';
import { useDebouncedValue } from '../../lib/useDebouncedValue';
import { ItemName } from './labels';

const MAX_ITEMS = 50;

export interface EventItemsPickerProps {
  value: string[];
  onChange: (ids: string[]) => void;
  /** Restricts the search to the event site. */
  site?: string;
}

/** Inventory items (machines, rooms, tools) booked by an event. */
export function EventItemsPicker({ value, onChange, site }: EventItemsPickerProps) {
  const { t } = useTranslation();
  const { can } = useSession();
  const readable = can(Permissions.inventoryRead);
  const [search, setSearch] = useState('');
  const q = useDebouncedValue(search.trim(), 300);
  const results = useQuery({
    queryKey: ['inventory', 'list', 'event-picker', q, site],
    queryFn: ({ signal }) => listItems({ q, site, limit: 10 }, signal),
    enabled: readable && q.length >= 2,
  });
  const found = q.length >= 2 ? (results.data?.items ?? []) : [];
  const full = value.length >= MAX_ITEMS;

  return (
    <fieldset className="checks">
      <legend>{t('eventsApp.fields.items')}</legend>
      {readable && (
        <NarrowSearch
          value={search}
          onChange={setSearch}
          label={t('eventsApp.items.search')}
          placeholder={t('eventsApp.items.searchPlaceholder')}
          count={q.length >= 2 ? found.length : undefined}
        />
      )}
      {found.length > 0 && (
        <ul className="list-plain" aria-label={t('eventsApp.items.results')}>
          {found.map((item) => (
            <li key={item.id}>
              <span>
                {item.name} <code className="muted">{item.short_code}</code>
              </span>
              <button
                type="button"
                className="button button-small"
                disabled={full || value.includes(item.id)}
                onClick={() => onChange([...value, item.id])}
              >
                {t('eventsApp.items.add')}
              </button>
            </li>
          ))}
        </ul>
      )}
      {value.length === 0 ? (
        <p className="muted">{t('eventsApp.items.none')}</p>
      ) : (
        <ul className="list-plain" aria-label={t('eventsApp.items.selected')}>
          {value.map((id) => (
            <li key={id}>
              <span>
                <ItemName id={id} />
              </span>
              <button
                type="button"
                className="button button-small"
                onClick={() => onChange(value.filter((x) => x !== id))}
              >
                {t('common.remove')}
              </button>
            </li>
          ))}
        </ul>
      )}
    </fieldset>
  );
}
