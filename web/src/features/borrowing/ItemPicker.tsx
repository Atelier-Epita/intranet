import { useQuery } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Plus, Trash01 } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listItems, resolveCode } from '../../api/inventory';
import { ProblemAlert } from '../../app/ProblemAlert';
import { NarrowSearch } from '../../components/NarrowSearch';
import { Pagination } from '../../components/Pagination';
import { QrScanner } from '../../components/QrScanner';
import { useCursorPagination } from '../../lib/useCursorPagination';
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

const ROW = 'flex min-h-12 items-center gap-3 px-3 py-2';

/** Items of a sheet: live QR scan, search (available items) and removal. */
export function ItemPicker({ items, onChange, site, onPhoto, disabled }: ItemPickerProps) {
  const { t } = useTranslation();
  const [search, setSearch] = useState('');
  const [notice, setNotice] = useState<string>();
  const [scanError, setScanError] = useState<unknown>(null);
  const q = useDebouncedValue(search.trim(), 300);
  const pager = useCursorPagination(JSON.stringify([site, q]));
  const browse = q === '' || q.length >= 2;
  const results = useQuery({
    queryKey: ['inventory', 'list', 'picker', q, site, pager.cursor],
    queryFn: ({ signal }) =>
      listItems(
        { q, site, status: 'available', sort: 'recent_usage', limit: 10, cursor: pager.cursor },
        signal,
      ),
    enabled: browse && !disabled,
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
      if (item.status !== 'available') {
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

  const found = browse ? (results.data?.items ?? []) : [];
  return (
    <div className="flex min-w-0 flex-col gap-4" data-ui>
      <QrScanner onCode={onCode} onPhoto={onPhoto} disabled={disabled} />
      {notice && (
        <p role="status" aria-live="polite" className="font-medium text-brand-secondary text-sm">
          {notice}
        </p>
      )}
      {scanError ? <ProblemAlert error={scanError} /> : null}
      <NarrowSearch
        value={search}
        onChange={setSearch}
        label={t('borrowing.items.search')}
        placeholder={t('borrowing.items.searchPlaceholder')}
        count={results.isSuccess && browse ? found.length : undefined}
      />
      {q === '' && <p className="text-sm text-tertiary">{t('borrowing.items.recent')}</p>}
      {browse && results.isFetching && (
        <p role="status" className="text-sm text-tertiary">
          {t('common.loading')}
        </p>
      )}
      {browse && results.isError && (
        <ProblemAlert error={results.error} onRetry={() => results.refetch()} />
      )}
      {browse && results.isSuccess && found.length === 0 && (
        <p className="text-sm text-tertiary">{t('ui.picker.noResults')}</p>
      )}
      {found.length > 0 && (
        <ul
          className="divide-y divide-secondary overflow-hidden rounded-xl ring-1 ring-secondary"
          aria-label={t('borrowing.items.results')}
        >
          {found.map((item) => (
            <li key={item.id} className={ROW}>
              <span className="min-w-0 flex-1">
                <span className="block truncate font-medium text-primary text-sm">{item.name}</span>
                <code className="text-tertiary text-xs">{item.short_code}</code>
              </span>
              <Button
                size="sm"
                color="secondary"
                iconLeading={Plus}
                isDisabled={disabled || ids.has(item.id)}
                onPress={() => add(pickedOf(item))}
              >
                {t('borrowing.items.add')}
              </Button>
            </li>
          ))}
        </ul>
      )}
      {browse && <Pagination {...pager.props(results.data?.next_cursor)} />}
      <section aria-labelledby="picked-items" className="flex flex-col gap-2">
        <h3 id="picked-items" className="font-semibold text-primary text-sm">
          {t('borrowing.items.selected', { count: items.length })}
        </h3>
        {items.length === 0 ? (
          <p className="text-sm text-tertiary">{t('borrowing.items.none')}</p>
        ) : (
          <ul className="divide-y divide-secondary overflow-hidden rounded-xl bg-secondary ring-1 ring-secondary">
            {items.map((item) => (
              <li key={item.id} className={ROW}>
                <span className="min-w-0 flex-1">
                  <span className="block truncate font-medium text-primary text-sm">
                    {item.name}
                  </span>
                  {item.short_code && (
                    <code className="text-tertiary text-xs">{item.short_code}</code>
                  )}
                </span>
                <Button
                  size="sm"
                  color="tertiary-destructive"
                  iconLeading={Trash01}
                  isDisabled={disabled}
                  aria-label={t('borrowing.items.removeOne', { name: item.name })}
                  onPress={() => onChange(items.filter((i) => i.id !== item.id))}
                />
              </li>
            ))}
          </ul>
        )}
      </section>
    </div>
  );
}
