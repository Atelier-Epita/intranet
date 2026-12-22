import { queryOptions } from '@tanstack/react-query';
import { getMyMember } from '../../api/members';

/** The caller's profile as loaded at the start of the visit (outside the `members` keys). */
export const onboardingKey = ['onboarding'] as const;

/** Loads that profile once per visit. */
export const ownMemberQuery = queryOptions({
  queryKey: onboardingKey,
  queryFn: ({ signal }) => getMyMember(signal),
  staleTime: Number.POSITIVE_INFINITY,
  gcTime: Number.POSITIVE_INFINITY,
});
