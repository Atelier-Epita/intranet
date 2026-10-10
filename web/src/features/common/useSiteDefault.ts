import { useQuery } from '@tanstack/react-query';
import { useEffect, useRef } from 'react';
import { getMyMember } from '../../api/members';
import type { Site } from '../../api/types';
import { useSession } from '../../app/SessionContext';

/** Initial site of a creation: first configured member site, or the sole available site. */
export function useSiteDefault(
  value: string,
  onChange: (site: string) => void,
  sites: Site[] | undefined,
  enabled: boolean,
) {
  const { me } = useSession();
  const applied = useRef(Boolean(value));
  const profile = useQuery({
    queryKey: ['members', 'me', me.id, 'site-default'],
    queryFn: async ({ signal }) => (await getMyMember(signal)).site_ids ?? [],
    enabled: enabled && !applied.current,
    staleTime: 5 * 60_000,
    retry: false,
  });
  const memberSite = profile.data?.find((id) => sites?.some((site) => site.id === id));
  const defaultSite =
    memberSite ?? (!profile.isPending && sites?.length === 1 ? sites[0]?.id : undefined);

  useEffect(() => {
    if (value) applied.current = true;
    if (enabled && !applied.current && defaultSite) {
      applied.current = true;
      onChange(defaultSite);
    }
  }, [value, defaultSite, enabled, onChange]);

  // Even clearing a field is an explicit choice; a late profile response must not undo it.
  return (site: string) => {
    applied.current = true;
    onChange(site);
  };
}
