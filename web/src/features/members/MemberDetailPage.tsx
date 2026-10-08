import { useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import { getMember } from '../../api/members';
import type { Member } from '../../api/memberTypes';
import { QueryState } from '../../app/QueryState';
import { Tabs, tabPanelProps } from '../../components/Tabs';
import { formatDateTime } from '../../lib/dates';
import { DepartureSection } from './DepartureSection';
import { HistoryTab } from './HistoryTab';
import { MandatesTab } from './MandatesTab';
import { ProfileTab } from './ProfileTab';
import { memberKeys, statusLabel, useStatuses } from './queries';
import { TermsTab } from './TermsTab';
import { TrainingsTab } from './TrainingsTab';

export const MEMBER_TABS = ['profile', 'history', 'mandates', 'trainings', 'memberships'] as const;
export type MemberTab = (typeof MEMBER_TABS)[number];

export interface MemberDetailPageProps {
  memberId: string;
  tab: MemberTab;
  onTab: (tab: MemberTab) => void;
}

/** Member detail with profile, history, mandates, trainings and membership terms tabs. */
export function MemberDetailPage({ memberId, tab, onTab }: MemberDetailPageProps) {
  const { t } = useTranslation();
  const query = useQuery({
    queryKey: memberKeys.detail(memberId),
    queryFn: ({ signal }) => getMember(memberId, false, signal),
  });
  return (
    <section aria-labelledby="member-title">
      <p>
        <Link to="/app/members">{t('members.backToList')}</Link>
      </p>
      <QueryState query={query} lines={8}>
        {(member) => (
          <>
            <MemberHeader member={member} />
            <Tabs
              label={t('members.tabs.label')}
              idPrefix="member"
              tabs={MEMBER_TABS.map((key) => ({ key, label: t(`members.tabs.${key}`) }))}
              value={tab}
              onChange={onTab}
            />
            <div {...tabPanelProps('member', tab)}>
              {tab === 'profile' && <ProfileTab member={member} />}
              {tab === 'history' && <HistoryTab memberId={member.id} />}
              {tab === 'mandates' && <MandatesTab memberId={member.id} />}
              {tab === 'trainings' && <TrainingsTab memberId={member.id} />}
              {tab === 'memberships' && <TermsTab memberId={member.id} />}
            </div>
            <DepartureSection member={member} />
          </>
        )}
      </QueryState>
    </section>
  );
}

function MemberHeader({ member }: { member: Member }) {
  const { t, i18n } = useTranslation();
  const statuses = useStatuses();
  return (
    <div className="page-header">
      <h1 id="member-title">{member.display_name || `${member.first_name} ${member.last_name}`}</h1>
      <span className="badge badge-accent">
        {statusLabel(statuses.data, member.status, i18n.language)}
      </span>
      {member.deleted_at && (
        <p className="warning" role="status">
          {t('members.departure.scheduled', {
            date: formatDateTime(member.purge_at, i18n.language),
          })}
        </p>
      )}
    </div>
  );
}
