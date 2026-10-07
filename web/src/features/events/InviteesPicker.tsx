import { useQuery } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import type { RoleEntry } from '../../api/authzTypes';
import { listDirectory } from '../../api/members';
import { NarrowSearch } from '../../components/NarrowSearch';
import { useDebouncedValue } from '../../lib/useDebouncedValue';
import { memberKeys } from '../members/queries';
import { MemberName, RoleName } from './labels';
import { useDirectoryRoles } from './queries';

export interface InviteesValue {
  user_ids: string[];
  role_ids: string[];
  project_role_ids: string[];
}

export interface InviteesPickerProps {
  value: InviteesValue;
  onChange: (patch: Partial<InviteesValue>) => void;
  /** Project of the event (its roles can be invited). */
  projectId?: string;
}

const toggle = (list: string[], id: string, on: boolean) =>
  on ? [...new Set([...list, id])] : list.filter((x) => x !== id);

/**
 * Invited members (search), global roles and project roles of a private event. Uses the
 * public directories, so any member creating an event can pick invitees.
 */
export function InviteesPicker({ value, onChange, projectId }: InviteesPickerProps) {
  const { t } = useTranslation();
  const globalRoles = useDirectoryRoles();
  const projectRoles = useDirectoryRoles(projectId, Boolean(projectId));

  return (
    <div>
      <MemberInvitees ids={value.user_ids} onChange={(user_ids) => onChange({ user_ids })} />
      <RoleChecks
        legend={t('eventsApp.invitees.roles')}
        roles={globalRoles.data}
        selected={value.role_ids}
        onChange={(role_ids) => onChange({ role_ids })}
      />
      {(projectId || value.project_role_ids.length > 0) && (
        <RoleChecks
          legend={t('eventsApp.invitees.projectRoles')}
          roles={projectRoles.data}
          selected={value.project_role_ids}
          onChange={(project_role_ids) => onChange({ project_role_ids })}
          projectId={projectId}
        />
      )}
    </div>
  );
}

interface RoleChecksProps {
  legend: string;
  roles?: RoleEntry[];
  selected: string[];
  onChange: (ids: string[]) => void;
  projectId?: string;
}

function RoleChecks({ legend, roles = [], selected, onChange, projectId }: RoleChecksProps) {
  const known = new Set(roles.map((r) => r.id));
  const unknown = selected.filter((id) => !known.has(id));
  return (
    <fieldset className="checks">
      <legend>{legend}</legend>
      {roles.map((r) => (
        <label key={r.id}>
          <input
            type="checkbox"
            checked={selected.includes(r.id)}
            onChange={(e) => onChange(toggle(selected, r.id, e.target.checked))}
          />{' '}
          {r.name}
        </label>
      ))}
      {unknown.map((id) => (
        <label key={id}>
          <input type="checkbox" checked onChange={() => onChange(toggle(selected, id, false))} />{' '}
          <RoleName id={id} projectId={projectId} />
        </label>
      ))}
    </fieldset>
  );
}

interface MemberInviteesProps {
  ids: string[];
  onChange: (ids: string[]) => void;
}

function MemberInvitees({ ids, onChange }: MemberInviteesProps) {
  const { t } = useTranslation();
  const [search, setSearch] = useState('');
  const q = useDebouncedValue(search.trim(), 300);
  const query = useQuery({
    queryKey: [...memberKeys.all, 'directory', 'search', q],
    queryFn: ({ signal }) => listDirectory({ q, limit: 10 }, signal),
    enabled: q.length >= 2,
  });
  const results = (q.length >= 2 ? (query.data?.items ?? []) : []).filter(
    (m) => !ids.includes(m.id),
  );
  return (
    <fieldset className="checks">
      <legend>{t('eventsApp.invitees.members')}</legend>
      <NarrowSearch
        value={search}
        onChange={setSearch}
        label={t('eventsApp.invitees.searchMembers')}
        placeholder={t('members.searchPlaceholder')}
        count={q.length >= 2 ? results.length : undefined}
      />
      {ids.map((id) => (
        <label key={id}>
          <input type="checkbox" checked onChange={() => onChange(toggle(ids, id, false))} />{' '}
          <MemberName id={id} />
        </label>
      ))}
      {results.map((m) => (
        <label key={m.id}>
          <input type="checkbox" checked={false} onChange={() => onChange([...ids, m.id])} />{' '}
          {m.display_name}
        </label>
      ))}
    </fieldset>
  );
}
