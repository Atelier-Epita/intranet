import { useQuery } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listItems, resolveCode } from '../../api/inventory';
import { ProblemAlert } from '../../app/ProblemAlert';
import { NarrowSearch } from '../../components/NarrowSearch';
import { QrScanner } from '../../components/QrScanner';
import { useDebouncedValue } from '../../lib/useDebouncedValue';
import { type PickedItem, pickedOf } from './queries';

export interface ItemPickerProps {
  items: PickedItem[];
  onChange: (items: PickedItem[]) => void;
  /** Restricts the search to a site (the sheet site once known). */
  site?: string;
  /** Fallback of the live scanner: a label photo analysed server-side. */
  onPhoto?: (file: File) => void;
  disabled?: boolean;
}

/** Items of a sheet: search (available items), live QR scan and removal. */
export function ItemPicker({ items, onChange, site, onPhoto, disabled }: ItemPickerProps) {
  const { t } = useTranslation();
  const [search, setSearch] = useState('');
  const [notice, setNotice] = useState<string>();
  const [scanError, setScanError] = useState<unknown>(null);
  const q = useDebouncedValue(search.trim(), 300);
  const results = useQuery({
    queryKey: ['inventory', 'list', 'picker', q, site],
    queryFn: ({ signal }) => listItems({ q, site, status: 'disponible', limit: 10 }, signal),
    enabled: q.length >= 2,
  });
  const ids = new Set(items.map((i) => i.id));

  function add(item: PickedItem) {
    if (ids.has(item.id)) {
      setNotice(t('borrowing.items.already', { name: item.name }));
      return;
    }
    if (items.length >= 100) return;
    onChange([...items, item]);
    setNotice(t('borrowing.items.added', { name: item.name }));
  }

  async function onCode(code: string) {
    setScanError(null);
    try {
      const item = await resolveCode(code);
      if (item.status !== 'disponible') {
        setNotice(
          t('borrowing.items.unavailable', {
            name: item.name,
            status: t(`inventory.statuses.${item.status}`),
          }),
        );
        return;
      }
      add(pickedOf(item));
    } catch (err) {
      setScanError(err);
    }
  }

  const found = q.length >= 2 ? (results.data?.items ?? []) : [];
  return (
    <div>
      <QrScanner onCode={onCode} onPhoto={onPhoto} disabled={disabled} />
      {notice && (
        <p role="status" aria-live="polite">
          {notice}
        </p>
      )}
      {scanError ? <ProblemAlert error={scanError} /> : null}
      <NarrowSearch
        value={search}
        onChange={setSearch}
        label={t('borrowing.items.search')}
        placeholder={t('borrowing.items.searchPlaceholder')}
        count={q.length >= 2 ? found.length : undefined}
      />
      {found.length > 0 && (
        <ul className="list-plain" aria-label={t('borrowing.items.results')}>
          {found.map((item) => (
            <li key={item.id}>
              <span>
                {item.name} <code className="muted">{item.short_code}</code>
              </span>
              <button
                type="button"
                className="button button-small"
                disabled={disabled || ids.has(item.id)}
                onClick={() => add(pickedOf(item))}
              >
                {t('borrowing.items.add')}
              </button>
            </li>
          ))}
        </ul>
      )}
      <h3>{t('borrowing.items.selected', { count: items.length })}</h3>
      {items.length === 0 ? (
        <p className="muted">{t('borrowing.items.none')}</p>
      ) : (
        <ul className="list-plain">
          {items.map((item) => (
            <li key={item.id}>
              <span>
                {item.name} {item.short_code && <code className="muted">{item.short_code}</code>}
              </span>
              <button
                type="button"
                className="button button-small"
                disabled={disabled}
                aria-label={t('borrowing.items.removeOne', { name: item.name })}
                onClick={() => onChange(items.filter((i) => i.id !== item.id))}
              >
                {t('common.remove')}
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
