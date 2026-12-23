import { useQuery } from '@tanstack/react-query';
import { useRouterState } from '@tanstack/react-router';
import { lazy, type ReactNode, Suspense } from 'react';
import { Skeleton } from '../../components/Skeleton';
import { GateFrame } from './GateFrame';
import { ownMemberQuery } from './queries';

const OnboardingPage = lazy(async () => ({
  default: (await import('./OnboardingPage')).OnboardingPage,
}));

/** Discord redirects here during the onboarding: it must complete the link, then come back. */
export const DISCORD_CALLBACK = '/app/profile/discord/callback';

/**
 * Replaces the whole private app (navigation and search included) by the onboarding page while
 * the member has to fill it. Checked once per visit, so a request from an administrator never
 * interrupts ongoing work; the app stays usable when the members service is down.
 */
export function OnboardingGate({ children }: { children: ReactNode }) {
  const pathname = useRouterState({ select: (s) => s.location.pathname });
  const { data } = useQuery(ownMemberQuery);
  if (!data?.onboarding_required || pathname === DISCORD_CALLBACK) return children;
  return (
    <GateFrame>
      <Suspense fallback={<Skeleton lines={6} />}>
        <OnboardingPage member={data} />
      </Suspense>
    </GateFrame>
  );
}
