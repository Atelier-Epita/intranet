import { useTranslation } from 'react-i18next';
import { getMember } from '../../api/members';
import type { Member } from '../../api/memberTypes';
import { DocSlideout } from '../../components/overlay/DocSlideout';
import { StatusBadge } from '../../components/StatusBadge';
import { Tabs, tabPanelProps } from '../../components/Tabs';
import { formatDateTime } from '../../lib/dates';
import { HistoryTab } from './HistoryTab';
import { MandatesTab } from './MandatesTab';
import { MEMBER_TABS, type MemberTab, useMemberPanel } from './overlays';
import { ProfileTab } from './ProfileTab';
import { memberKeys, memberName, useStatusLabel } from './queries';
import { TermsTab } from './TermsTab';
import { TrainingsTab } from './TrainingsTab';

/** Member slide-out (`?panel=member&id=…&tab=…`): header and one tab per aspect. */
export function MemberPanel() {
  const { t, i18n } = useTranslation();
  const panel = useMemberPanel();
  const statusLabel = useStatusLabel();
  return (
    <DocSlideout
      panel={panel}
      queryKey={memberKeys.detail}
      load={(id, signal) => getMember(id, false, signal)}
      title={(m) => (m ? memberName(m) : t('members.detailTitle'))}
      status={(m) => (
        <span className="flex flex-wrap items-center gap-2">
          <StatusBadge tone="brand">{statusLabel(m.status)}</StatusBadge>
          {m.deleted_at && (
            <StatusBadge tone="error">
              {t('members.departure.scheduled', {
                date: formatDateTime(m.purge_at, i18n.language),
              })}
            </StatusBadge>
          )}
        </span>
      )}
    >
      {(m) => (
        <MemberTabs
          member={m}
          tab={panel.get('tab')}
          onTab={(tab) => panel.open({ id: m.id, tab }, { replace: true })}
        />
      )}
    </DocSlideout>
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
