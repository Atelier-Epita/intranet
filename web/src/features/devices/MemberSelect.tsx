import { useQuery } from '@tanstack/react-query';
import { useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listDirectory } from '../../api/members';
import { useDebouncedValue } from '../../lib/useDebouncedValue';
import { memberKeys } from '../members/queries';

export interface MemberSelectProps {
  /** Selected member ID ('' when none). */
  value: string;
  onChange: (userId: string) => void;
}

/** Single member choice searched in the members directory (display names only). */
export function MemberSelect({ value, onChange }: MemberSelectProps) {
  const { t } = useTranslation();
  const id = useId();
  const [search, setSearch] = useState('');
  const q = useDebouncedValue(search.trim(), 300);
  const results = useQuery({
    queryKey: [...memberKeys.lists(), 'directory', q],
    queryFn: ({ signal }) => listDirectory({ q, limit: 10 }, signal),
    enabled: q.length >= 2,
  });
  const selected = useQuery({
    queryKey: [...memberKeys.lists(), 'directory', 'ids', value],
    queryFn: ({ signal }) => listDirectory({ ids: [value] }, signal),
    enabled: Boolean(value),
    staleTime: 5 * 60_000,
  });
  const name = selected.data?.items[0]?.display_name ?? value;
  return (
    <fieldset className="field">
      <legend>{t('devices.prints.member')}</legend>
      {value ? (
        <p className="actions">
          <span>{name}</span>
          <button type="button" className="button button-small" onClick={() => onChange('')}>
            {t('devices.prints.clearMember')}
          </button>
        </p>
      ) : (
        <p className="muted hint">{t('devices.prints.noMember')}</p>
      )}
      <label htmlFor={id}>{t('devices.prints.searchMember')}</label>
      <input
        id={id}
        type="search"
        className="input"
        autoComplete="off"
        value={search}
        onChange={(e) => setSearch(e.target.value)}
      />
      {q.length >= 2 && (
        <ul className="list-plain" aria-label={t('devices.prints.memberResults')}>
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
                {t('devices.prints.pick')}
              </button>
            </li>
          ))}
          {results.isSuccess && results.data.items.length === 0 && (
            <li className="muted">{t('devices.prints.noResult')}</li>
          )}
        </ul>
      )}
    </fieldset>
  );
}
