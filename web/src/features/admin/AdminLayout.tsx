import { Link, Outlet } from '@tanstack/react-router';
import { FeaturedIcon } from '@ui/foundations/featured-icon/featured-icon';
import {
  Announcement02,
  Building07,
  CheckDone01,
  ClipboardCheck,
  FileCheck02,
  FileShield02,
  Key01,
  MessageChatSquare,
  ShieldTick,
  UsersCheck,
} from '@untitledui/icons';
import type { FC, ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import { useSession } from '../../app/SessionContext';
import { PageHeader } from '../../components/PageHeader';
import { type AdminSection, visibleSections } from './sections';

/** Administration routes (non-elevated permissions; only the API keys need admin mode). */
export function AdminLayout() {
  return <Outlet />;
}

const ICONS: Record<AdminSection['key'], FC<{ className?: string }>> = {
  roles: ShieldTick,
  assignments: UsersCheck,
  apiKeys: Key01,
  organization: Building07,
  statuses: CheckDone01,
  trainingTypes: ClipboardCheck,
  documents: FileCheck02,
  audit: FileShield02,
  notifications: Announcement02,
  discord: MessageChatSquare,
};

/** Hub page: one card per section the user may open. */
export function AdminHome() {
  const { t } = useTranslation();
  const { can } = useSession();
  return (
    <section aria-labelledby="admin-title" data-ui>
      <PageHeader
        titleId="admin-title"
        title={t('app.modules.admin')}
        description={t('admin.lead')}
      />
      <nav aria-label={t('admin.navLabel')}>
        <ul className="grid @4xl:grid-cols-3 @md:grid-cols-2 gap-4">
          {visibleSections(can).map((s) => (
            <li key={s.key}>
              <Link
                to={s.to}
                className="flex h-full items-start gap-4 rounded-xl bg-primary p-5 shadow-xs outline-focus-ring ring-1 ring-secondary transition hover:bg-primary_hover hover:ring-primary focus-visible:outline-2 focus-visible:outline-offset-2"
              >
                <FeaturedIcon icon={ICONS[s.key]} color="brand" theme="light" size="md" />
                <span className="min-w-0">
                  <span className="block font-semibold text-md text-primary">
                    {t(`admin.sections.${s.key}`)}
                  </span>
                  <span className="mt-1 block text-sm text-tertiary">
                    {t(`admin.descriptions.${s.key}`)}
                  </span>
                </span>
              </Link>
            </li>
          ))}
        </ul>
      </nav>
    </section>
  );
}

/** Page header of an administration section with a link back to the hub. */
export function AdminHeader({
  section,
  actions,
}: {
  section: AdminSection['key'];
  actions?: ReactNode;
}) {
  const { t } = useTranslation();
  return (
    <PageHeader
      titleId={`admin-${section}-title`}
      title={t(`admin.sections.${section}`)}
      description={t(`admin.descriptions.${section}`)}
      eyebrow={
        <Link to="/app/admin" className="font-semibold text-brand-secondary hover:underline">
          {t('app.modules.admin')}
        </Link>
      }
      actions={actions}
    />
  );
}
