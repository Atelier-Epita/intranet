import { Avatar } from '@ui/base/avatar/avatar';
import { Users01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { listMembers } from '../../api/discord';
import type { DiscordMember, DiscordRole } from '../../api/discordTypes';
import { QueryState } from '../../app/QueryState';
import { initials } from '../../app/UserMenu';
import { EmptyState } from '../../components/EmptyState';
import { NarrowSearch } from '../../components/NarrowSearch';
import { Pagination } from '../../components/Pagination';
import { StatusBadge } from '../../components/StatusBadge';
import { usePagedList } from '../../lib/usePagedList';
import { useSearchText } from '../../lib/useSearchText';
import { discordKeys } from './queries';
import { useGuildRoles } from './RoleMappingsTab';
import { RoleBadge } from './ui';

/** Live member list of a guild (never stored), searchable by name. */
export function MembersTab({ guildId }: { guildId: string }) {
  const { t } = useTranslation();
  const { text, setText, q } = useSearchText();
  const { query, pagination } = usePagedList(
    discordKeys.members(guildId),
    { query: q },
    (params, signal) => listMembers(guildId, params, signal),
  );
  const roles = useGuildRoles(guildId);
  const byId = new Map((roles.data ?? []).map((r) => [r.id, r]));

  return (
    <div className="flex flex-col gap-4">
      <NarrowSearch
        value={text}
        onChange={setText}
        label={t('discord.members.search')}
        placeholder={t('discord.members.search')}
      />
      <QueryState query={query} lines={6}>
        {({ items }) =>
          items.length === 0 ? (
            <EmptyState compact icon={Users01} title={t('discord.members.empty')} />
          ) : (
            <ul className="divide-secondary ring-secondary flex flex-col divide-y rounded-xl ring-1">
              {items.map((m) => (
                <MemberRow key={m.user_id} member={m} byId={byId} />
              ))}
            </ul>
          )
        }
      </QueryState>
      <Pagination {...pagination} />
    </div>
  );
}

function MemberRow({ member, byId }: { member: DiscordMember; byId: Map<string, DiscordRole> }) {
  const { t } = useTranslation();
  const name = member.display_name || member.username;
  const roles = member.role_ids
    .flatMap((id) => byId.get(id) ?? [])
    .sort((a, b) => b.position - a.position);
  return (
    <li className="flex items-start gap-3 px-4 py-3">
      {/* Initials only: a picture would tell Discord who is looked at, and by whom. */}
      <Avatar size="sm" initials={initials(name)} className="shrink-0" />
      <div className="min-w-0 flex-1">
        <p className="flex flex-wrap items-center gap-x-2 gap-y-1">
          <span className="text-primary truncate text-sm font-medium">{name}</span>
          {member.bot && (
            <StatusBadge tone="blue" dot={false}>
              {t('discord.members.bot')}
            </StatusBadge>
          )}
          {member.linked && <StatusBadge tone="success">{t('discord.members.linked')}</StatusBadge>}
        </p>
        <p className="text-tertiary truncate text-xs">@{member.username}</p>
        {roles.length > 0 && (
          <div className="mt-1.5 flex flex-wrap gap-1.5">
            {roles.map((r) => (
              <RoleBadge key={r.id} role={r} />
            ))}
          </div>
        )}
      </div>
    </li>
  );
}
