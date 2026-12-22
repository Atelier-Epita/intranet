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
            <ul className="flex flex-col divide-y divide-secondary rounded-xl ring-1 ring-secondary">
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
      <Avatar
        size="sm"
        src={member.avatar_url || undefined}
        alt={name}
        initials={initials(name)}
        className="shrink-0"
      />
      <div className="min-w-0 flex-1">
        <p className="flex flex-wrap items-center gap-x-2 gap-y-1">
          <span className="truncate font-medium text-primary text-sm">{name}</span>
          {member.bot && (
            <StatusBadge tone="blue" dot={false}>
              {t('discord.members.bot')}
            </StatusBadge>
          )}
          {member.linked && <StatusBadge tone="success">{t('discord.members.linked')}</StatusBadge>}
        </p>
        <p className="truncate text-tertiary text-xs">@{member.username}</p>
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
