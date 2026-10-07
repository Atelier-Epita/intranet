import { useQuery } from '@tanstack/react-query';
import { useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listDirectory } from '../../api/members';
import { useDebouncedValue } from '../../lib/useDebouncedValue';
import { memberKeys } from '../members/queries';

export interface UserLinkPickerProps {
  value: string;
  onChange: (userId: string) => void;
}

/** Optional link of a customer to a member, searched in the members directory. */
export function UserLinkPicker({ value, onChange }: UserLinkPickerProps) {
  const { t } = useTranslation();
  const id = useId();
  const [search, setSearch] = useState('');
  const q = useDebouncedValue(search.trim(), 300);
  const results = useQuery({
    queryKey: [...memberKeys.lists(), 'directory', q],
    queryFn: ({ signal }) => listDirectory({ q, limit: 10 }, signal),
    enabled: q.length >= 2,
  });
  const linked = useQuery({
    queryKey: [...memberKeys.lists(), 'directory', 'ids', value],
    queryFn: ({ signal }) => listDirectory({ ids: [value] }, signal),
    enabled: Boolean(value),
    staleTime: 5 * 60_000,
  });
  const name = linked.data?.items[0]?.display_name ?? value;
  return (
    <fieldset className="field">
      <legend>{t('finance.parties.userLink')}</legend>
      {value ? (
        <p className="actions">
          <span>{t('finance.parties.linkedTo', { name })}</span>
          <button type="button" className="button button-small" onClick={() => onChange('')}>
            {t('finance.parties.unlink')}
          </button>
        </p>
      ) : (
        <p className="muted hint">{t('finance.parties.notLinked')}</p>
      )}
      <label htmlFor={id}>{t('finance.parties.searchMember')}</label>
      <input
        id={id}
        type="search"
        className="input"
        autoComplete="off"
        value={search}
        onChange={(e) => setSearch(e.target.value)}
      />
      {q.length >= 2 && (
        <ul className="list-plain" aria-label={t('finance.parties.memberResults')}>
          {(results.data?.items ?? []).map((m) => (
            <li key={m.id}>
              <span>{m.display_name}</span>
              <button
                type="button"
                className="button button-small"
                onClick={() => {
                  onChange(m.id);
                  setSearch('');
                }}
              >
                {t('finance.parties.link')}
              </button>
            </li>
          ))}
          {results.isSuccess && results.data.items.length === 0 && (
            <li className="muted">{t('finance.parties.noMember')}</li>
          )}
        </ul>
      )}
    </fieldset>
  );
}
