import { BadgeWithButton } from '@ui/base/badges/badges';
import { Checkbox } from '@ui/base/checkbox/checkbox';
import { useTranslation } from 'react-i18next';
import type { RoleEntry } from '../../api/authzTypes';
import { listDirectory } from '../../api/members';
import type { DirectoryEntry } from '../../api/memberTypes';
import { AsyncPicker } from '../../components/form/AsyncPicker';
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
    <div className="flex flex-col gap-4">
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
  if (roles.length === 0 && unknown.length === 0) return null;
  return (
    <fieldset className="min-w-0">
      <legend className="mb-2 font-medium text-secondary text-sm">{legend}</legend>
      <div className="flex flex-wrap gap-x-4 gap-y-2">
        {roles.map((r) => (
          <Checkbox
            key={r.id}
            label={r.name}
            isSelected={selected.includes(r.id)}
            onChange={(on) => onChange(toggle(selected, r.id, on))}
          />
        ))}
        {unknown.map((id) => (
          <Checkbox
            key={id}
            label={<RoleName id={id} projectId={projectId} />}
            isSelected
            onChange={() => onChange(toggle(selected, id, false))}
          />
        ))}
      </div>
    </fieldset>
  );
}

interface MemberInviteesProps {
  ids: string[];
  onChange: (ids: string[]) => void;
}

function MemberInvitees({ ids, onChange }: MemberInviteesProps) {
  const { t } = useTranslation();
  return (
    <div className="flex flex-col gap-2">
      <AsyncPicker<DirectoryEntry>
        // Remounted after each pick so the search field empties.
        key={ids.length}
        label={t('eventsApp.invitees.searchMembers')}
        placeholder={t('members.searchPlaceholder')}
        value=""
        onChange={(id) => onChange(toggle(ids, id, true))}
        search={async (q, signal) =>
          (await listDirectory({ q, limit: 10 }, signal)).items.filter((m) => !ids.includes(m.id))
        }
        queryKey={[...memberKeys.all, 'directory', 'search', ids.join()]}
        getId={(m) => m.id}
        getLabel={(m) => m.display_name}
      />
      {ids.length > 0 && (
        <ul aria-label={t('eventsApp.invitees.members')} className="flex flex-wrap gap-2">
          {ids.map((id) => (
            <li key={id}>
              <BadgeWithButton
                color="blue"
                size="md"
                buttonLabel={t('eventsApp.invitees.remove')}
                onButtonClick={() => onChange(toggle(ids, id, false))}
              >
                <MemberName id={id} />
              </BadgeWithButton>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
