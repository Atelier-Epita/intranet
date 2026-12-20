import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Edit01, ShieldTick } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { listDirectoryRoles } from '../../api/authz';
import { listDiscordRoles, listRoleMappings } from '../../api/discord';
import type { DiscordRole, Guild, RoleMapping } from '../../api/discordTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { EmptyState } from '../../components/EmptyState';
import { Pagination } from '../../components/Pagination';
import { Skeleton } from '../../components/Skeleton';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { discordKeys, fetchAll, useMappingModal } from './queries';
import { RoleMappingModal } from './RoleMappingModal';
import { RoleBadge } from './ui';

/** Guild roles a mapping can target, highest first; `@everyone` (the guild ID) is left out. */
export function useGuildRoles(guildId: string) {
  return useQuery({
    queryKey: discordKeys.roles(guildId),
    queryFn: async ({ signal }) =>
      (await fetchAll((p, s) => listDiscordRoles(guildId, p, s), signal))
        .filter((r) => r.id !== guildId)
        .sort((a, b) => b.position - a.position),
  });
}

/** Intranet role → Discord roles of a guild; one modal edits a role's targets. */
export function RoleMappingsTab({ guild }: { guild: Guild }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const modal = useMappingModal();
  const pager = useCursorPagination();
  const intranet = useQuery({
    queryKey: ['authz', 'directory', 'roles', 'global', pager.cursor],
    queryFn: ({ signal }) => listDirectoryRoles({ cursor: pager.cursor, limit: 25 }, signal),
    placeholderData: keepPreviousData,
  });
  const roles = useGuildRoles(guild.id);
  const mappings = useQuery({
    queryKey: discordKeys.mappings(guild.id),
    queryFn: ({ signal }) =>
      fetchAll((p, s) => listRoleMappings(guild.id, p, s), signal).then(
        (items) => new Map(items.map((m) => [m.intranet_role_id, m])),
      ),
  });
  const error = intranet.error ?? roles.error ?? mappings.error;
  if (error) {
    return (
      <ProblemAlert
        error={error}
        onRetry={() => {
          void intranet.refetch();
          void roles.refetch();
          void mappings.refetch();
        }}
      />
    );
  }
  if (!intranet.data || !roles.data || !mappings.data) return <Skeleton lines={6} />;

  const byId = new Map(roles.data.map((r) => [r.id, r]));
  const editing = intranet.data.items.find((r) => r.id === modal.id);
  const canUpdate = can(Permissions.discordGuildUpdate);
  return (
    <div className="flex flex-col gap-4">
      <p className="text-sm text-tertiary">{t('discord.mappings.lead')}</p>
      {intranet.data.items.length === 0 ? (
        <EmptyState compact icon={ShieldTick} title={t('discord.mappings.noRoles')} />
      ) : (
        <ul className="flex flex-col divide-y divide-secondary rounded-xl ring-1 ring-secondary">
          {intranet.data.items.map((role) => (
            <MappingRow
              key={role.id}
              name={role.name}
              targets={targetsOf(mappings.data.get(role.id), byId)}
              onEdit={canUpdate ? () => modal.open({ item: role.id }) : undefined}
            />
          ))}
        </ul>
      )}
      <Pagination {...pager.props(intranet.data.next_cursor)} />
      {canUpdate && modal.isOpen && modal.id && (
        <RoleMappingModal
          guild={guild}
          intranetRoleId={modal.id}
          intranetRoleName={editing?.name}
          roles={roles.data}
          selected={mappings.data.get(modal.id)?.discord_role_ids ?? []}
          onClose={modal.close}
        />
      )}
    </div>
  );
}

/** Discord roles of a mapping; deleted roles are skipped. */
function targetsOf(mapping: RoleMapping | undefined, byId: Map<string, DiscordRole>) {
  return (mapping?.discord_role_ids ?? []).flatMap((id) => {
    const role = byId.get(id);
    return role ? [role] : [];
  });
}

function MappingRow({
  name,
  targets,
  onEdit,
}: {
  name: string;
  targets: DiscordRole[];
  onEdit?: () => void;
}) {
  const { t } = useTranslation();
  return (
    <li className="flex flex-wrap items-center gap-3 px-4 py-3">
      <div className="min-w-0 flex-1 basis-48">
        <p className="truncate font-medium text-primary text-sm">{name}</p>
        <div className="mt-1 flex flex-wrap gap-1.5">
          {targets.length === 0 ? (
            <span className="text-sm text-tertiary">{t('discord.mappings.none')}</span>
          ) : (
            targets.map((r) => <RoleBadge key={r.id} role={r} />)
          )}
        </div>
      </div>
      {onEdit && (
        <Button
          color="secondary"
          size="sm"
          iconLeading={Edit01}
          onPress={onEdit}
          aria-label={t('discord.mappings.editFor', { name })}
        >
          {t('common.edit')}
        </Button>
      )}
    </li>
  );
}
