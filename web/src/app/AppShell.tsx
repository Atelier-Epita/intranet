import { QueryClientProvider } from '@tanstack/react-query';
import { Link, Outlet, useNavigate } from '@tanstack/react-router';
import { Menu02, XClose } from '@untitledui/icons';
import { useState } from 'react';
import {
  Button as AriaButton,
  Dialog as AriaDialog,
  Modal as AriaModal,
  ModalOverlay as AriaModalOverlay,
  RouterProvider as AriaRouterProvider,
} from 'react-aria-components';
import { useTranslation } from 'react-i18next';
import type { Me } from '../api/types';
import { Logo } from '../components/Logo';
import { ConfirmProvider } from '../components/overlay/ConfirmDialog';
import { Toaster } from '../components/toast';
import { NotificationBell } from './NotificationBell';
import { queryClient } from './queryClient';
import { SearchBar } from './SearchBar';
import { SessionProvider } from './SessionContext';
import { SideNav } from './SideNav';
import { StepUpProvider } from './StepUpDialog';
import { iconButton } from './styles';
import { UserMenu } from './UserMenu';
import { useAdminMode } from './useAdminMode';

const NAV_ID = 'app-sidenav';

/**
 * Private application layout. Wide screens: fixed rectangular sidebar + sticky top bar.
 * Below `lg`: the sidebar becomes a modal drawer opened from the top bar.
 */
export function AppShell({ me, can }: { me: Me; can: (p?: string) => boolean }) {
  const { t } = useTranslation();
  const [navOpen, setNavOpen] = useState(false);
  const [adminMode] = useAdminMode();
  const navigate = useNavigate();

  return (
    <QueryClientProvider client={queryClient}>
      <SessionProvider value={{ me, can }}>
        {/* React Aria links (Untitled buttons with href, menus) navigate through the router. */}
        <AriaRouterProvider navigate={(href) => void navigate({ href })}>
          <ConfirmProvider>
            <StepUpProvider>
              <div className="min-h-dvh bg-primary" data-admin={adminMode}>
                <aside className="fixed inset-y-0 left-0 z-30 hidden w-sidebar lg:block">
                  <SideNav can={can} id={NAV_ID} />
                </aside>
                <AriaModalOverlay
                  isOpen={navOpen}
                  onOpenChange={setNavOpen}
                  isDismissable
                  className="entering:fade-in exiting:fade-out fixed inset-0 z-50 entering:animate-in exiting:animate-out bg-black/40 lg:hidden"
                >
                  <AriaModal className="entering:slide-in-from-left exiting:slide-out-to-left h-full w-[min(18rem,85vw)] entering:animate-in exiting:animate-out">
                    <AriaDialog
                      aria-label={t('app.navLabel')}
                      className="relative h-full outline-hidden"
                    >
                      <SideNav
                        can={can}
                        id={`${NAV_ID}-drawer`}
                        onNavigate={() => setNavOpen(false)}
                      />
                      <AriaButton
                        slot="close"
                        className="absolute top-4 right-3 inline-flex size-10 cursor-pointer items-center justify-center text-primary hover:bg-primary_hover"
                      >
                        <XClose className="size-5" aria-hidden="true" />
                        <span className="sr-only">{t('ui.shell.closeMenu')}</span>
                      </AriaButton>
                    </AriaDialog>
                  </AriaModal>
                </AriaModalOverlay>

                <div className="flex min-h-dvh flex-col lg:pl-sidebar">
                  <header
                    className="sticky top-0 z-20 flex h-topbar items-center gap-2 border-secondary border-b bg-primary px-2 sm:gap-3 sm:px-4 lg:px-6"
                    data-ui
                  >
                    <AriaButton
                      className={`${iconButton} lg:hidden`}
                      aria-expanded={navOpen}
                      aria-controls={`${NAV_ID}-drawer`}
                      onPress={() => setNavOpen(true)}
                    >
                      <Menu02 className="size-6" aria-hidden="true" />
                      <span className="sr-only">{t('common.openMenu')}</span>
                    </AriaButton>
                    <Link
                      to="/app"
                      className="hidden shrink-0 text-primary sm:block lg:hidden"
                      aria-label={t('app.modules.dashboard')}
                    >
                      <Logo className="block h-auto w-24" title={t('common.logoAlt')} />
                    </Link>
                    <div className="min-w-0 flex-1">
                      <SearchBar />
                    </div>
                    <div className="flex shrink-0 items-center gap-1">
                      <NotificationBell />
                      <UserMenu me={me} />
                    </div>
                  </header>
                  {adminMode && (
                    <p
                      className="bg-brand-500 px-4 py-1.5 text-center font-semibold text-black text-sm"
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
                      className="legacy-flow mx-auto w-full min-w-0 max-w-[90rem] flex-1 px-4 py-6 outline-hidden sm:px-6 lg:px-8 lg:py-8"
                    >
                      <Outlet />
                    </main>
                  </div>
                </div>
                <Toaster />
              </div>
            </StepUpProvider>
          </ConfirmProvider>
        </AriaRouterProvider>
      </SessionProvider>
    </QueryClientProvider>
  );
}
