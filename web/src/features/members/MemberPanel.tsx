import { useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { getMember } from '../../api/members';
import type { Member } from '../../api/memberTypes';
import { QueryState } from '../../app/QueryState';
import { AppSlideout } from '../../components/overlay/AppSlideout';
import { StatusBadge } from '../../components/StatusBadge';
import { Tabs, tabPanelProps } from '../../components/Tabs';
import { formatDateTime } from '../../lib/dates';
import { HistoryTab } from './HistoryTab';
import { MandatesTab } from './MandatesTab';
import { MEMBER_TABS, type MemberTab, useMemberPanel } from './overlays';
import { ProfileTab } from './ProfileTab';
import { memberKeys, memberName, statusLabel, useStatuses } from './queries';
import { TermsTab } from './TermsTab';
import { TrainingsTab } from './TrainingsTab';

/** Member slide-out (`?panel=member&id=…&tab=…`): header and one tab per aspect. */
export function MemberPanel() {
  const { t, i18n } = useTranslation();
  const panel = useMemberPanel();
  const statuses = useStatuses();
  const id = panel.id ?? '';
  const query = useQuery({
    queryKey: memberKeys.detail(id),
    queryFn: ({ signal }) => getMember(id, false, signal),
    enabled: panel.isOpen && id !== '',
  });
  const member = query.data;
  return (
    <AppSlideout
      isOpen={panel.isOpen && id !== ''}
      onOpenChange={panel.onOpenChange}
      size="lg"
      title={member ? memberName(member) : t('members.detailTitle')}
      description={
        member && (
          <span className="flex flex-wrap items-center gap-2">
            <StatusBadge tone="brand">
              {statusLabel(statuses.data, member.status, i18n.language)}
            </StatusBadge>
            {member.deleted_at && (
              <StatusBadge tone="error">
                {t('members.departure.scheduled', {
                  date: formatDateTime(member.purge_at, i18n.language),
                })}
              </StatusBadge>
            )}
          </span>
        )
      }
    >
      <QueryState query={query} lines={8}>
        {(m) => (
          <MemberTabs
            member={m}
            tab={panel.get('tab')}
            onTab={(tab) => panel.open({ id: m.id, tab }, { replace: true })}
          />
        )}
      </QueryState>
    </AppSlideout>
  );
}

interface MemberTabsProps {
  member: Member;
  tab?: string;
  onTab: (tab: MemberTab) => void;
}

function MemberTabs({ member, tab, onTab }: MemberTabsProps) {
  const { t } = useTranslation();
  const active = MEMBER_TABS.find((k) => k === tab) ?? 'profile';
  const prefix = `member-${member.id}`;
  return (
    <>
      <Tabs
        label={t('members.tabs.label')}
        idPrefix={prefix}
        tabs={MEMBER_TABS.map((key) => ({ key, label: t(`members.tabs.${key}`) }))}
        value={active}
        onChange={onTab}
      />
      <div {...tabPanelProps(prefix, active)} className="outline-hidden">
        {active === 'profile' && <ProfileTab member={member} />}
        {active === 'history' && <HistoryTab memberId={member.id} />}
        {active === 'mandates' && <MandatesTab memberId={member.id} />}
        {active === 'trainings' && <TrainingsTab memberId={member.id} />}
        {active === 'memberships' && <TermsTab memberId={member.id} />}
      </div>
    </>
  );
}
