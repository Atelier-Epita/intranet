import { useQuery } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listProjectScopeRoles, listRoles } from '../../api/authz';
import type { Role } from '../../api/authzTypes';
import { listMembers } from '../../api/members';
import { useSession } from '../../app/SessionContext';
import { NarrowSearch } from '../../components/NarrowSearch';
import { Permissions } from '../../lib/permissions';
import { useDebouncedValue } from '../../lib/useDebouncedValue';
import { memberKeys } from '../members/queries';
import { MemberName, RoleName } from './labels';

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

/** Invited members (search), global roles and project roles of a private event. */
export function InviteesPicker({ value, onChange, projectId }: InviteesPickerProps) {
  const { t } = useTranslation();
  const { can } = useSession();
  const canRoles = can(Permissions.rolesRead);
  const globalRoles = useQuery({
    queryKey: ['authz', 'roles', 'global', 'picker'],
    queryFn: ({ signal }) => listRoles({ limit: 200 }, signal),
    enabled: canRoles,
    staleTime: 5 * 60_000,
  });
  const projectRoles = useQuery({
    queryKey: ['authz', 'roles', 'project', projectId],
    queryFn: ({ signal }) => listProjectScopeRoles(projectId ?? '', { limit: 200 }, signal),
    enabled: canRoles && Boolean(projectId),
    staleTime: 5 * 60_000,
  });

  return (
    <div>
      <MemberInvitees
        ids={value.user_ids}
        onChange={(user_ids) => onChange({ user_ids })}
        searchable={can(Permissions.membersRead)}
      />
      <RoleChecks
        legend={t('eventsApp.invitees.roles')}
        roles={globalRoles.data?.items}
        selected={value.role_ids}
        onChange={(role_ids) => onChange({ role_ids })}
        unavailable={!canRoles}
      />
      {(projectId || value.project_role_ids.length > 0) && (
        <RoleChecks
          legend={t('eventsApp.invitees.projectRoles')}
          roles={projectRoles.data?.items}
          selected={value.project_role_ids}
          onChange={(project_role_ids) => onChange({ project_role_ids })}
          unavailable={!canRoles}
        />
      )}
    </div>
  );
}

interface RoleChecksProps {
  legend: string;
  roles?: Role[];
  selected: string[];
  onChange: (ids: string[]) => void;
  unavailable: boolean;
}

function RoleChecks({ legend, roles = [], selected, onChange, unavailable }: RoleChecksProps) {
  const { t } = useTranslation();
  const known = new Set(roles.map((r) => r.id));
  const unknown = selected.filter((id) => !known.has(id));
  return (
    <fieldset className="checks">
      <legend>{legend}</legend>
      {unavailable && <p className="muted hint">{t('eventsApp.invitees.rolesUnavailable')}</p>}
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
          <RoleName id={id} />
        </label>
      ))}
    </fieldset>
  );
}

interface MemberInviteesProps {
  ids: string[];
  onChange: (ids: string[]) => void;
  searchable: boolean;
}

function MemberInvitees({ ids, onChange, searchable }: MemberInviteesProps) {
  const { t } = useTranslation();
  const [search, setSearch] = useState('');
  const q = useDebouncedValue(search.trim(), 300);
  const query = useQuery({
    queryKey: [...memberKeys.lists(), 'event-picker', q],
    queryFn: ({ signal }) => listMembers({ q, limit: 10 }, signal),
    enabled: searchable && q.length >= 2,
  });
  const results = (q.length >= 2 ? (query.data?.items ?? []) : []).filter(
    (m) => !ids.includes(m.id),
  );
  return (
    <fieldset className="checks">
      <legend>{t('eventsApp.invitees.members')}</legend>
      {searchable ? (
        <NarrowSearch
          value={search}
          onChange={setSearch}
          label={t('eventsApp.invitees.searchMembers')}
          placeholder={t('members.searchPlaceholder')}
          count={q.length >= 2 ? results.length : undefined}
        />
      ) : (
        <p className="muted hint">{t('eventsApp.invitees.membersUnavailable')}</p>
      )}
      {ids.map((id) => (
        <label key={id}>
          <input type="checkbox" checked onChange={() => onChange(toggle(ids, id, false))} />{' '}
          <MemberName id={id} />
        </label>
      ))}
      {results.map((m) => (
        <label key={m.id}>
          <input type="checkbox" checked={false} onChange={() => onChange([...ids, m.id])} />{' '}
          {m.display_name || `${m.first_name} ${m.last_name}`}{' '}
          <span className="muted hint">{m.workspace_email}</span>
        </label>
      ))}
    </fieldset>
  );
}
