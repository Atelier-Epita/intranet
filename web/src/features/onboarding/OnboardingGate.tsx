import { useQuery } from '@tanstack/react-query';
import { useRouterState } from '@tanstack/react-router';
import { lazy, type ReactNode, Suspense } from 'react';
import { getMyMember } from '../../api/members';
import { Skeleton } from '../../components/Skeleton';
import { onboardingKey } from './queries';

const OnboardingPage = lazy(async () => ({
  default: (await import('./OnboardingPage')).OnboardingPage,
}));

/** Discord redirects here during the onboarding: it must complete the link, then come back. */
const DISCORD_CALLBACK = '/app/profile/discord/callback';

/**
 * Replaces every private page by the onboarding form while the member has to fill it. Checked
 * once per visit, so a request from an administrator never interrupts ongoing work; the app
 * stays usable when the members service is down.
 */
export function OnboardingGate({ children }: { children: ReactNode }) {
  const pathname = useRouterState({ select: (s) => s.location.pathname });
  const { data } = useQuery({
    queryKey: onboardingKey,
    queryFn: ({ signal }) => getMyMember(signal),
    staleTime: Number.POSITIVE_INFINITY,
    gcTime: Number.POSITIVE_INFINITY,
  });
  if (!data?.onboarding_required || pathname === DISCORD_CALLBACK) return children;
  return (
    <Suspense fallback={<Skeleton lines={6} />}>
      <OnboardingPage member={data} />
    </Suspense>
  );
}
