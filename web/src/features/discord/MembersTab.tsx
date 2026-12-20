import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { Avatar } from '@ui/base/avatar/avatar';
import { Users01 } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listMembers } from '../../api/discord';
import type { DiscordMember, DiscordRole } from '../../api/discordTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { EmptyState } from '../../components/EmptyState';
import { NarrowSearch } from '../../components/NarrowSearch';
import { Pagination } from '../../components/Pagination';
import { Skeleton } from '../../components/Skeleton';
import { StatusBadge } from '../../components/StatusBadge';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { useDebouncedValue } from '../../lib/useDebouncedValue';
import { discordKeys } from './queries';
import { useGuildRoles } from './RoleMappingsTab';
import { initialsOf, RoleBadge } from './ui';

/** Live member list of a guild (never stored), searchable by name. */
export function MembersTab({ guildId }: { guildId: string }) {
  const { t } = useTranslation();
  const [search, setSearch] = useState('');
  const debounced = useDebouncedValue(search.trim(), 300);
  // Searches start at two characters, like every search field.
  const query = debounced.length >= 2 ? debounced : '';
  const pager = useCursorPagination(query);
  const members = useQuery({
    queryKey: discordKeys.members(guildId, query, pager.cursor),
    queryFn: ({ signal }) =>
      listMembers(guildId, { query: query || undefined, cursor: pager.cursor, limit: 25 }, signal),
    placeholderData: keepPreviousData,
  });
  const roles = useGuildRoles(guildId);
  const byId = new Map((roles.data ?? []).map((r) => [r.id, r]));

  return (
    <div className="flex flex-col gap-4">
      <NarrowSearch
        value={search}
        onChange={setSearch}
        label={t('discord.members.search')}
        placeholder={t('discord.members.search')}
      />
      {members.isError ? (
        <ProblemAlert error={members.error} onRetry={() => members.refetch()} />
      ) : !members.data ? (
        <Skeleton lines={6} />
      ) : members.data.items.length === 0 ? (
        <EmptyState compact icon={Users01} title={t('discord.members.empty')} />
      ) : (
        <ul className="flex flex-col divide-y divide-secondary rounded-xl ring-1 ring-secondary">
          {members.data.items.map((m) => (
            <MemberRow key={m.user_id} member={m} byId={byId} />
          ))}
        </ul>
      )}
      <Pagination {...pager.props(members.data?.next_cursor)} />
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
        initials={initialsOf(name)}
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
