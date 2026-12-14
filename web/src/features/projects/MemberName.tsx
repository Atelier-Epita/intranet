import { useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { getMember } from '../../api/members';
import { useSession } from '../../app/SessionContext';
import { Permissions } from '../../lib/permissions';
import { ResourceHover } from '../hovercard/HoverCard';
import { memberKeys } from '../members/queries';

/** Display name of a member when readable, "you" for the caller, its ID otherwise. */
export function MemberName({ id, erased }: { id: string; erased?: boolean }) {
  const { t } = useTranslation();
  const { me, can } = useSession();
  const enabled = !erased && id !== me.id && can(Permissions.membersRead);
  const query = useQuery({
    queryKey: memberKeys.detail(id),
    queryFn: ({ signal }) => getMember(id, false, signal),
    enabled,
    retry: false,
    staleTime: 5 * 60_000,
  });
  if (erased) return t('projects.formerMember', { id: id.slice(0, 8) });
  if (id === me.id) return t('projects.you');
  return query.data ? (
    <ResourceHover kind="member" id={id}>
      <span>{query.data.display_name}</span>
    </ResourceHover>
  ) : (
    <code>{id}</code>
  );
}
