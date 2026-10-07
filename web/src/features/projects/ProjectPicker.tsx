import { useQuery } from '@tanstack/react-query';
import { type KeyboardEvent, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { getProject, listProjects } from '../../api/projects';
import type { Project } from '../../api/projectTypes';
import { useDebouncedValue } from '../../lib/useDebouncedValue';
import { projectKeys } from './queries';

export interface ProjectPickerProps {
  /** Selected project ID ('' when none). */
  value: string;
  onChange: (id: string, project?: Project) => void;
  /** Input id, so that an external `<label htmlFor>` names the picker. */
  id?: string;
  name?: string;
  'aria-invalid'?: boolean;
  'aria-describedby'?: string;
  /** Restricts the search to a site. */
  site?: string;
  disabled?: boolean;
}

/**
 * Project combobox: type at least two characters to search projects by name or tag, pick one
 * with the mouse or the keyboard (arrows, Enter, Escape). The selected project's name is shown,
 * falling back to its ID when it cannot be read.
 */
export function ProjectPicker({ value, onChange, site, disabled, ...input }: ProjectPickerProps) {
  const { t } = useTranslation();
  const generated = useId();
  const inputId = input.id ?? generated;
  const listId = `${inputId}-list`;
  const [text, setText] = useState('');
  const [editing, setEditing] = useState(false);
  const [active, setActive] = useState(0);
  const [picked, setPicked] = useState<Pick<Project, 'id' | 'name'> | null>(null);
  const q = useDebouncedValue(text.trim(), 250);
  const searching = editing && q.length >= 2;
  const results = useQuery({
    queryKey: [...projectKeys.lists(), 'picker', q, site],
    queryFn: ({ signal }) => listProjects({ q, site, limit: 10 }, signal),
    enabled: searching,
  });
  const known = picked?.id === value ? picked : null;
  const resolved = useQuery({
    queryKey: projectKeys.detail(value),
    queryFn: ({ signal }) => getProject(value, signal),
    enabled: Boolean(value) && !known,
    retry: false,
    staleTime: 5 * 60_000,
  });
  const selectedName = known?.name ?? resolved.data?.name ?? value;
  const options = searching ? (results.data?.items ?? []) : [];
  const open = editing && options.length > 0;

  function choose(p: Project) {
    setPicked({ id: p.id, name: p.name });
    setEditing(false);
    setText('');
    onChange(p.id, p);
  }

  function onKeyDown(e: KeyboardEvent<HTMLInputElement>) {
    if (e.key === 'Escape') {
      setEditing(false);
      setText('');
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
    <div className="project-picker">
      <div className="actions">
        <input
          {...input}
          id={inputId}
          className="input"
          type="text"
          role="combobox"
          autoComplete="off"
          aria-autocomplete="list"
          aria-expanded={open}
          aria-controls={listId}
          aria-activedescendant={open ? `${listId}-${active}` : undefined}
          placeholder={t('projects.picker.placeholder')}
          disabled={disabled}
          value={editing ? text : value ? selectedName : ''}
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
            aria-label={t('projects.picker.clear')}
            onClick={() => {
              setPicked(null);
              onChange('');
            }}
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
            {p.name} <span className="muted hint">{p.site_id}</span>
          </div>
        ))}
      </div>
      {searching && results.isSuccess && options.length === 0 && (
        <p className="muted hint" role="status">
          {t('projects.picker.none')}
        </p>
      )}
    </div>
  );
}
