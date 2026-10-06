import { useQuery } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listMembers } from '../../api/members';
import type { Member } from '../../api/memberTypes';
import { NarrowSearch } from '../../components/NarrowSearch';
import { useDebouncedValue } from '../../lib/useDebouncedValue';
import { memberKeys } from '../members/queries';

export interface MemberPickerProps {
  selected: Member[];
  onChange: (members: Member[]) => void;
}

/** Debounced member search with multi-selection. */
export function MemberPicker({ selected, onChange }: MemberPickerProps) {
  const { t } = useTranslation();
  const [search, setSearch] = useState('');
  const q = useDebouncedValue(search.trim(), 300);
  const query = useQuery({
    queryKey: [...memberKeys.lists(), 'picker', q],
    queryFn: ({ signal }) => listMembers({ q, limit: 10 }, signal),
    enabled: q.length >= 2,
  });
  const ids = new Set(selected.map((m) => m.id));
  const toggle = (m: Member) =>
    onChange(ids.has(m.id) ? selected.filter((s) => s.id !== m.id) : [...selected, m]);
  const results = q.length >= 2 ? (query.data?.items ?? []) : [];

  return (
    <div>
      <NarrowSearch
        value={search}
        onChange={setSearch}
        label={t('assignments.searchMembers')}
        placeholder={t('members.searchPlaceholder')}
        count={q.length >= 2 ? results.length : undefined}
      />
      {query.isFetching && <p className="muted">{t('common.loading')}</p>}
      <fieldset className="checks">
        <legend className="visually-hidden">{t('assignments.searchMembers')}</legend>
        {[...selected, ...results.filter((m) => !ids.has(m.id))].map((m) => (
          <label key={m.id}>
            <input type="checkbox" checked={ids.has(m.id)} onChange={() => toggle(m)} />
            {m.display_name || `${m.first_name} ${m.last_name}`}{' '}
            <span className="muted hint">{m.workspace_email}</span>
          </label>
        ))}
      </fieldset>
    </div>
  );
}
