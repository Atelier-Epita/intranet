import { useQuery } from '@tanstack/react-query';
import { Avatar } from '@ui/base/avatar/avatar';
import { fileUrl } from '../../api/files';
import type { Member } from '../../api/memberTypes';
import { initials } from '../../app/UserMenu';
import { memberName } from './queries';

/** Profile photo of a member (initials when missing or unavailable). */
export function MemberAvatar({ member }: { member: Member }) {
  const key = member.avatar_key ?? '';
  const thumb = useQuery({
    queryKey: ['files', 'url', key, 'thumb'],
    queryFn: ({ signal }) => fileUrl(key, 'thumb', signal),
    staleTime: 60_000,
    enabled: key !== '',
  });
  const name = memberName(member);
  return <Avatar size="xl" src={thumb.data?.url} alt={name} initials={initials(name)} />;
}
