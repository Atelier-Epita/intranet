import { Link } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import type { Member } from '../../api/memberTypes';
import { statusLabel, useStatuses } from './queries';

export interface MembersTableProps {
  members: Member[];
  selected: Set<string>;
  onSelect: (selected: Set<string>) => void;
}

/** Members of the current page with selection checkboxes for bulk actions. */
export function MembersTable({ members, selected, onSelect }: MembersTableProps) {
  const { t, i18n } = useTranslation();
  const statuses = useStatuses();
  if (members.length === 0) return <p className="muted">{t('members.empty')}</p>;

  const allSelected = members.every((m) => selected.has(m.id));
  function toggle(id: string) {
    const next = new Set(selected);
    if (next.has(id)) next.delete(id);
    else next.add(id);
    onSelect(next);
  }
  function toggleAll() {
    const next = new Set(selected);
    for (const m of members) {
      if (allSelected) next.delete(m.id);
      else next.add(m.id);
    }
    onSelect(next);
  }

  return (
    <div className="table-wrap">
      <table className="table">
        <caption className="visually-hidden">{t('members.title')}</caption>
        <thead>
          <tr>
            <th scope="col">
              <input
                type="checkbox"
                aria-label={t('members.selectPage')}
                checked={allSelected}
                onChange={toggleAll}
              />
            </th>
            <th scope="col">{t('members.fields.name')}</th>
            <th scope="col">{t('members.fields.workspaceEmail')}</th>
            <th scope="col">{t('members.fields.status')}</th>
            <th scope="col">{t('members.fields.poles')}</th>
            <th scope="col">{t('members.fields.sites')}</th>
          </tr>
        </thead>
        <tbody>
          {members.map((m) => (
            <tr key={m.id}>
              <td>
                <input
                  type="checkbox"
                  aria-label={t('members.select', { name: m.display_name })}
                  checked={selected.has(m.id)}
                  onChange={() => toggle(m.id)}
                />
              </td>
              <td>
                <Link to="/app/members/$memberId" params={{ memberId: m.id }}>
                  {m.display_name || `${m.first_name} ${m.last_name}`}
                </Link>{' '}
                {m.deleted_at && (
                  <span className="badge badge-danger">{t('members.departed')}</span>
                )}
              </td>
              <td>{m.workspace_email}</td>
              <td>{statusLabel(statuses.data, m.status, i18n.language)}</td>
              <td>{(m.poles ?? []).map((p) => t(`members.poles.${p}`)).join(', ')}</td>
              <td>{(m.site_ids ?? []).join(', ')}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
