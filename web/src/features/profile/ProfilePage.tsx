import { useQuery } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { exportMyData, getMyMember } from '../../api/members';
import type { Member } from '../../api/memberTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { Spoiler } from '../../components/Spoiler';
import { formatDate } from '../../lib/dates';
import { saveDownload } from '../../lib/download';
import { Permissions } from '../../lib/permissions';
import { CalendarTokenSection } from '../events/CalendarTokenSection';
import { MemberEditForm } from '../members/MemberEditModal';
import { memberKeys } from '../members/queries';
import { NotificationSettings } from '../notifications/NotificationSettings';
import { ApiKeysSection } from './ApiKeysSection';
import { LoginHistory } from './LoginHistory';

/** The user's own profile, GDPR export, notification settings, API keys and login history. */
export function ProfilePage() {
  const { t } = useTranslation();
  const { can } = useSession();
  const query = useQuery({
    queryKey: memberKeys.me(),
    queryFn: ({ signal }) => getMyMember(signal),
  });
  return (
    <section aria-labelledby="profile-title">
      <h1 id="profile-title">{t('profile.title')}</h1>
      <QueryState query={query} lines={6}>
        {(member) => <MyProfile member={member} />}
      </QueryState>
      <ExportSection />
      {can(Permissions.eventsRead) && <CalendarTokenSection />}
      <NotificationSettings />
      <ApiKeysSection />
      <LoginHistory />
    </section>
  );
}

function MyProfile({ member }: { member: Member }) {
  const { t, i18n } = useTranslation();
  const [editing, setEditing] = useState(false);
  return (
    <div>
      {editing && (
        <MemberEditForm
          member={member}
          privateLoaded
          mode="self"
          onClose={() => setEditing(false)}
        />
      )}
      <dl className="dl">
        <dt>{t('members.fields.name')}</dt>
        <dd>
          {member.first_name} {member.last_name}
        </dd>
        <dt>{t('members.fields.display_name')}</dt>
        <dd>{member.display_name || '—'}</dd>
        <dt>{t('members.fields.workspaceEmail')}</dt>
        <dd>{member.workspace_email}</dd>
        <dt>{t('members.fields.pronouns')}</dt>
        <dd>{member.pronouns || '—'}</dd>
        <dt>{t('members.fields.locale')}</dt>
        <dd>{member.locale === 'en' ? t('prefs.en') : t('prefs.fr')}</dd>
      </dl>
      <h2 className="hint">{t('members.private.title')}</h2>
      <Spoiler label={t('members.private.title')}>
        <dl className="dl">
          <dt>{t('members.fields.personal_email')}</dt>
          <dd>{member.private?.personal_email || '—'}</dd>
          <dt>{t('members.fields.phone')}</dt>
          <dd>{member.private?.phone || '—'}</dd>
          <dt>{t('members.fields.birth_date')}</dt>
          <dd>{formatDate(member.private?.birth_date, i18n.language) || '—'}</dd>
        </dl>
      </Spoiler>
      <p>
        <button type="button" className="button" onClick={() => setEditing(true)}>
          {t('members.edit.open')}
        </button>
      </p>
    </div>
  );
}

function ExportSection() {
  const { t } = useTranslation();
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<unknown>(null);
  async function onExport() {
    setPending(true);
    setError(null);
    try {
      saveDownload(await exportMyData());
    } catch (err) {
      setError(err);
    } finally {
      setPending(false);
    }
  }
  return (
    <section className="section" aria-labelledby="export-title">
      <h2 id="export-title">{t('profile.export.title')}</h2>
      <p className="muted">{t('profile.export.lead')}</p>
      <button type="button" className="button" disabled={pending} onClick={onExport}>
        {t('profile.export.button')}
      </button>
      {error ? <ProblemAlert error={error} /> : null}
    </section>
  );
}
