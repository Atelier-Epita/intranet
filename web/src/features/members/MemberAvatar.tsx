import { Avatar } from '@ui/base/avatar/avatar';
import type { Member } from '../../api/memberTypes';
import { initials } from '../../app/UserMenu';
import { useThumbnail } from '../../lib/useThumbnail';
import { memberName } from './queries';

/** Profile photo of a member (initials when missing or unavailable). */
export function MemberAvatar({ member }: { member: Member }) {
  const thumb = useThumbnail(member.avatar_key ?? '');
  const name = memberName(member);
  return <Avatar size="xl" src={thumb.data?.url} alt={name} initials={initials(name)} />;
}
