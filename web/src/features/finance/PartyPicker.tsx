import { useQuery } from '@tanstack/react-query';
import { type KeyboardEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { getParty, listParties } from '../../api/finance';
import type { Party, PartyRole } from '../../api/financeTypes';
import { useDebouncedValue } from '../../lib/useDebouncedValue';
import { financeKeys } from './queries';

export interface PartyPickerProps {
  party: PartyRole;
  value: string;
  onChange: (id: string, party?: Party) => void;
  id: string;
  name?: string;
  'aria-invalid'?: boolean;
  'aria-describedby'?: string;
  disabled?: boolean;
}

/** Customer or supplier combobox (two characters minimum, arrows, Enter, Escape). */
export function PartyPicker({
  party: role,
  value,
  onChange,
  disabled,
  ...input
}: PartyPickerProps) {
  const { t } = useTranslation();
  const listId = `${input.id}-list`;
  const [text, setText] = useState('');
  const [editing, setEditing] = useState(false);
  const [active, setActive] = useState(0);
  const q = useDebouncedValue(text.trim(), 250);
  const searching = editing && q.length >= 2;
  const results = useQuery({
    queryKey: [...financeKeys.list(role), 'picker', q],
    queryFn: ({ signal }) => listParties(role, { q, limit: 10 }, signal),
    enabled: searching,
  });
  const resolved = useQuery({
    queryKey: financeKeys.detail(role, value),
    queryFn: ({ signal }) => getParty(role, value, signal),
    enabled: Boolean(value),
    retry: false,
    staleTime: 5 * 60_000,
  });
  const options = searching ? (results.data?.items ?? []) : [];
  const open = editing && options.length > 0;

  function choose(p: Party) {
    setEditing(false);
    setText('');
    onChange(p.id, p);
  }

  function onKeyDown(e: KeyboardEvent<HTMLInputElement>) {
    if (e.key === 'Escape') {
      setEditing(false);
      return;
    }
    if (!open) return;
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault();
      const delta = e.key === 'ArrowDown' ? 1 : -1;
      setActive((a) => (a + delta + options.length) % options.length);
    } else if (e.key === 'Enter') {
      e.preventDefault();
      const option = options[active];
      if (option) choose(option);
    }
  }

  return (
    <div>
      <div className="actions">
        <input
          {...input}
          className="input"
          type="text"
          role="combobox"
          autoComplete="off"
          aria-autocomplete="list"
          aria-expanded={open}
          aria-controls={listId}
          aria-activedescendant={open ? `${listId}-${active}` : undefined}
          placeholder={t('finance.parties.picker.placeholder')}
          disabled={disabled}
          value={editing ? text : value ? (resolved.data?.name ?? value) : ''}
          onFocus={() => {
            setEditing(true);
            setText('');
            setActive(0);
          }}
          onBlur={() => setEditing(false)}
          onChange={(e) => {
            setText(e.target.value);
            setActive(0);
          }}
          onKeyDown={onKeyDown}
        />
        {value && !disabled && (
          <button
            type="button"
            className="button button-small"
            aria-label={t('finance.parties.picker.clear')}
            onClick={() => onChange('')}
          >
            ×
          </button>
        )}
      </div>
      <div id={listId} role="listbox" className="list-plain" hidden={!open}>
        {options.map((p, i) => (
          <div
            key={p.id}
            id={`${listId}-${i}`}
            role="option"
            tabIndex={-1}
            aria-selected={i === active}
            className={i === active ? 'badge-accent' : undefined}
            onMouseDown={(e) => {
              e.preventDefault();
              choose(p);
            }}
          >
            {p.name} <span className="muted hint">{p.account_code}</span>
          </div>
        ))}
      </div>
      {searching && results.isSuccess && options.length === 0 && (
        <p className="muted hint" role="status">
          {t('finance.parties.picker.none')}
        </p>
      )}
    </div>
  );
}
