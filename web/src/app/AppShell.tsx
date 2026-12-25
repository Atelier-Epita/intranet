import { QueryClientProvider } from '@tanstack/react-query';
import { Link, Outlet, useNavigate } from '@tanstack/react-router';
import { type CSSProperties, useState } from 'react';
import { RouterProvider as AriaRouterProvider } from 'react-aria-components';
import { useTranslation } from 'react-i18next';
import type { Me } from '../api/types';
import { Logo } from '../components/Logo';
import { ConfirmProvider } from '../components/overlay/ConfirmDialog';
import { ResizeHandle } from '../components/ResizeHandle';
import { Toaster } from '../components/toast';
import { DocumentsGate } from '../features/documents/DocumentsGate';
import { OnboardingGate } from '../features/onboarding/OnboardingGate';
import { useStoredWidth } from '../lib/useStoredWidth';
import { BottomSheet } from './BottomSheet';
import { MobileBar } from './MobileBar';
import { NotificationBell } from './NotificationBell';
import { queryClient } from './queryClient';
import { SearchBar } from './SearchBar';
import { SessionProvider } from './SessionContext';
import { ShareButton } from './ShareButton';
import { SideNav } from './SideNav';
import { StepUpProvider } from './StepUpDialog';
import { UserMenu } from './UserMenu';
import { useAccountPrefs } from './useAccountPrefs';
import { useAdminMode } from './useAdminMode';

const NAV_ID = 'app-sidenav';

/** Sidebar widths in rem. Under `labels` there is no room for them: it folds to the icons. */
const SIDEBAR = { icons: 4.5, labels: 11.25, initial: 12, max: 17 };

/** Runs the preference sync inside the query provider. */
function AccountPrefs({ userId }: { userId: string }) {
  useAccountPrefs(userId);
  return null;
}

/**
 * Private application layout. Wide screens: fixed, resizable rectangular sidebar + sticky top bar.
 * Below `lg`: a bottom bar for the thumb; the full menu rises from the bottom.
 */
export function AppShell({ me, can }: { me: Me; can: (p?: string) => boolean }) {
  const { t } = useTranslation();
  const [navOpen, setNavOpen] = useState(false);
  const [adminMode] = useAdminMode();
  const navigate = useNavigate();
  const [chosen, setChosen] = useStoredWidth('sidebar');
  const wanted = chosen ?? SIDEBAR.initial;
  const compact = wanted < SIDEBAR.labels;
  const sidebar = compact ? SIDEBAR.icons : Math.min(wanted, SIDEBAR.max);

  return (
    <QueryClientProvider client={queryClient}>
      <SessionProvider value={{ me, can }}>
        {/* React Aria links (Untitled buttons with href, menus) navigate through the router. */}
        <AriaRouterProvider navigate={(href) => void navigate({ href })}>
          <AccountPrefs userId={me.id} />
          <ConfirmProvider>
            <StepUpProvider>
              <OnboardingGate>
                <DocumentsGate>
                  <div
                    className="bg-primary min-h-dvh"
                    data-admin={adminMode}
                    style={{ '--spacing-sidebar': `${sidebar}rem` } as CSSProperties}
                  >
                    <aside className="w-sidebar fixed inset-y-0 left-0 z-30 hidden lg:block">
                      <SideNav can={can} id={NAV_ID} compact={compact} />
                      <ResizeHandle
                        label={t('ui.shell.resizeMenu')}
                        value={sidebar}
                        min={SIDEBAR.icons}
                        max={SIDEBAR.max}
                        unfoldAt={SIDEBAR.labels}
                        onResize={setChosen}
                      />
                    </aside>
                    <BottomSheet
                      title={t('app.navLabel')}
                      closeLabel={t('ui.shell.closeMenu')}
                      isOpen={navOpen}
                      onOpenChange={setNavOpen}
                    >
                      <SideNav
                        can={can}
                        id={`${NAV_ID}-drawer`}
                        onNavigate={() => setNavOpen(false)}
                        inSheet
                      />
                    </BottomSheet>

                    <div className="lg:pl-sidebar flex min-h-dvh flex-col">
                      <header
                        className="min-h-topbar border-secondary bg-primary sticky top-0 z-20 flex flex-wrap items-center gap-2 border-b px-2 py-2 sm:gap-3 sm:px-4 lg:px-6"
                        data-ui
                      >
                        <Link
                          to="/app"
                          className="text-primary hidden shrink-0 sm:block lg:hidden"
                          aria-label={t('app.modules.dashboard')}
                        >
                          <Logo className="block h-auto w-24" title={t('common.logoAlt')} />
                        </Link>
                        <div className="min-w-0 flex-[1_1_8rem]">
                          <SearchBar />
                        </div>
                        <div className="ml-auto flex shrink-0 items-center gap-1">
                          <ShareButton />
                          <NotificationBell />
                          <UserMenu me={me} />
                        </div>
                      </header>
                      {adminMode && (
                        <p
                          className="bg-brand-500 px-4 py-1.5 text-center text-sm font-semibold text-black"
                          role="status"
                          data-ui
                        >
                          {t('user.adminModeOn')}
                        </p>
                      )}
                      <div className="paper flex flex-1 flex-col">
                        <main
                          id="main"
                          tabIndex={-1}
                          className="legacy-flow @container w-full min-w-0 flex-1 px-4 py-6 outline-hidden max-lg:pb-28 sm:px-6 lg:px-8 lg:py-8"
                        >
                          <Outlet />
                        </main>
                      </div>
                    </div>
                    <MobileBar can={can} menuOpen={navOpen} onMenu={() => setNavOpen(true)} />
                  </div>
                </DocumentsGate>
              </OnboardingGate>
              <Toaster />
            </StepUpProvider>
          </ConfirmProvider>
        </AriaRouterProvider>
      </SessionProvider>
    </QueryClientProvider>
  );
}
