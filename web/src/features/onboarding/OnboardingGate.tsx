import { useQuery } from '@tanstack/react-query';
import { useRouterState } from '@tanstack/react-router';
import { lazy, type ReactNode, Suspense } from 'react';
import { useTranslation } from 'react-i18next';
import { getMyMember } from '../../api/members';
import { useSession } from '../../app/SessionContext';
import { UserMenu } from '../../app/UserMenu';
import { Logo } from '../../components/Logo';
import { Skeleton } from '../../components/Skeleton';
import { onboardingKey } from './queries';

const OnboardingPage = lazy(async () => ({
  default: (await import('./OnboardingPage')).OnboardingPage,
}));

/** Discord redirects here during the onboarding: it must complete the link, then come back. */
const DISCORD_CALLBACK = '/app/profile/discord/callback';

/**
 * Replaces the whole private app (navigation and search included) by the onboarding page while the member has to fill it. Checked
 * once per visit, so a request from an administrator never interrupts ongoing work; the app
 * stays usable when the members service is down.
 */
export function OnboardingGate({ children }: { children: ReactNode }) {
  const { t } = useTranslation();
  const { me } = useSession();
  const pathname = useRouterState({ select: (s) => s.location.pathname });
  const { data } = useQuery({
    queryKey: onboardingKey,
    queryFn: ({ signal }) => getMyMember(signal),
    staleTime: Number.POSITIVE_INFINITY,
    gcTime: Number.POSITIVE_INFINITY,
  });
  if (!data?.onboarding_required || pathname === DISCORD_CALLBACK) return children;
  return (
    <div className="paper flex min-h-dvh flex-col">
      <header
        className="flex h-topbar items-center justify-between border-secondary border-b bg-primary px-4 sm:px-6"
        data-ui
      >
        <Logo className="block h-auto w-28" title={t('common.logoAlt')} />
        <UserMenu me={me} />
      </header>
      <main id="main" tabIndex={-1} className="w-full flex-1 px-4 py-8 outline-hidden sm:px-6">
        <Suspense fallback={<Skeleton lines={6} />}>
          <OnboardingPage member={data} />
        </Suspense>
      </main>
    </div>
  );
}
