import { useMutation, useQuery } from '@tanstack/react-query';
import { useNavigate, useRouter, useRouterState } from '@tanstack/react-router';
import { Button } from '@ui/base/buttons/button';
import { Download01, Edit01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { exportMyData, getMyMember } from '../../api/members';
import type { Member } from '../../api/memberTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { Card } from '../../components/Card';
import { DetailList } from '../../components/DetailList';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { PageHeader } from '../../components/PageHeader';
import { Spoiler } from '../../components/Spoiler';
import { Tabs, tabPanelProps } from '../../components/Tabs';
import { saveDownload } from '../../lib/download';
import { Permissions } from '../../lib/permissions';
import { LinkedAccountsCard } from '../discord/LinkedAccountsCard';
import { CalendarTokenSection } from '../events/CalendarTokenSection';
import { MemberAvatar } from '../members/MemberAvatar';
import { MemberEditForm } from '../members/MemberEditModal';
import { PrivateDetails } from '../members/PrivateDetails';
import { memberKeys } from '../members/queries';
import { NotificationSettings, SETTINGS_ANCHOR } from '../notifications/NotificationSettings';
import { ApiKeysSection } from './ApiKeysSection';
import { LoginHistory } from './LoginHistory';
import { PROFILE_TABS, type ProfileTab } from './search';
import { TwoFactorSection } from './TwoFactorSection';

/** Active tab from `?tab=` (or the legacy `#notifications` anchor) and its setter. */
function useProfileTab(): [ProfileTab, (tab: ProfileTab) => void] {
  const router = useRouter();
  const navigate = useNavigate();
  const location = useRouterState({ select: (s) => s.location });
  const search = location.search as Record<string, unknown>;
  const fromHash = location.hash === SETTINGS_ANCHOR ? 'notifications' : undefined;
  const tab = PROFILE_TABS.find((t) => t === search.tab) ?? fromHash ?? 'profile';
  const set = (next: ProfileTab) =>
    void navigate({
      href: `${location.pathname}${router.options.stringifySearch({ ...search, tab: next })}`,
      replace: true,
    });
  return [tab, set];
}

/** The user's own profile, data export, calendar feed, security and notification settings. */
export function ProfilePage() {
  const { t } = useTranslation();
  const { can } = useSession();
  const [tab, setTab] = useProfileTab();
  const query = useQuery({
    queryKey: memberKeys.me(),
    queryFn: ({ signal }) => getMyMember(signal),
  });
  return (
    <section aria-labelledby="profile-title" data-ui>
      <PageHeader titleId="profile-title" title={t('profile.title')} />
      <Tabs
        label={t('profile.tabs.label')}
        idPrefix="profile"
        tabs={PROFILE_TABS.map((key) => ({ key, label: t(`profile.tabs.${key}`) }))}
        value={tab}
        onChange={setTab}
      />
      <div {...tabPanelProps('profile', tab)} className="flex flex-col gap-6 outline-hidden">
        {tab === 'profile' && (
          <>
            <Card title={t('profile.identity')}>
              <QueryState query={query} lines={6}>
                {(member) => <MyProfile member={member} />}
              </QueryState>
            </Card>
            <ExportCard />
            {can(Permissions.eventsRead) && (
              <Card title={t('calendarToken.title')}>
                <CalendarTokenSection withHeading={false} />
              </Card>
            )}
            <LinkedAccountsCard />
          </>
        )}
        {tab === 'security' && (
          <>
            <Card title={t('profile.mfa.title')}>
              <TwoFactorSection />
            </Card>
            <Card title={t('apiKeys.title')}>
              <ApiKeysSection />
            </Card>
            <Card title={t('profile.logins.title')}>
              <LoginHistory />
            </Card>
          </>
        )}
        {tab === 'notifications' && <NotificationSettings />}
      </div>
    </section>
  );
}

function MyProfile({ member }: { member: Member }) {
  const { t } = useTranslation();
  const edit = useRouteOverlay('profile-edit');
  return (
    <div className="flex flex-col gap-5">
      <MemberAvatar member={member} />
      <DetailList
        items={[
          { label: t('members.fields.name'), value: `${member.first_name} ${member.last_name}` },
          { label: t('members.fields.display_name'), value: member.display_name },
          { label: t('members.fields.workspaceEmail'), value: member.workspace_email, wide: true },
          { label: t('members.fields.pronouns'), value: member.pronouns },
          {
            label: t('members.fields.locale'),
            value: member.locale === 'en' ? t('prefs.en') : t('prefs.fr'),
          },
        ]}
      />
      <section aria-labelledby="profile-private-title" className="flex flex-col gap-2">
        <h3 id="profile-private-title" className="text-primary text-sm font-semibold">
          {t('members.private.title')}
        </h3>
        <Spoiler label={t('members.private.title')}>
          <div className="font-sans">
            <PrivateDetails value={member.private} />
          </div>
        </Spoiler>
      </section>
      <div>
        <Button color="secondary" size="sm" iconLeading={Edit01} onPress={() => edit.open()}>
          {t('members.edit.open')}
        </Button>
      </div>
      {edit.isOpen && (
        <MemberEditForm member={member} privateLoaded mode="self" onClose={edit.close} />
      )}
    </div>
  );
}

function ExportCard() {
  const { t } = useTranslation();
  const download = useMutation({ mutationFn: exportMyData, onSuccess: saveDownload });

  return (
    <Card title={t('profile.export.title')} description={t('profile.export.lead')}>
      <div className="flex flex-col gap-3">
        <div>
          <Button
            color="secondary"
            size="sm"
            iconLeading={Download01}
            onPress={() => download.mutate()}
            isLoading={download.isPending}
            showTextWhileLoading
          >
            {t('profile.export.button')}
          </Button>
        </div>
        {download.isError && <ProblemAlert error={download.error} />}
      </div>
    </Card>
  );
}
