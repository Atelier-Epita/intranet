import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { CheckVerified01, Server01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { authorizeGuild, listGuilds } from '../../api/discord';
import type { Guild, GuildStatus } from '../../api/discordTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { useStepUpRetry } from '../../app/stepUp';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { useConfirm } from '../../components/overlay/ConfirmDialog';
import { StatusBadge } from '../../components/StatusBadge';
import { toast } from '../../components/toast';
import { formatDate } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { discordKeys, useGuildPanel, useRevokeModal } from './queries';
import { GuildIcon } from './ui';

/** One list of guilds: authorized ones open the slide-out, pending ones can be authorized. */
export function GuildSection({ status }: { status: GuildStatus }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const confirm = useConfirm();
  const retry = useStepUpRetry();
  const panel = useGuildPanel();
  const revoke = useRevokeModal();
  const pager = useCursorPagination();
  const canAuthorize = can(Permissions.discordGuildAuthorize);
  const query = useQuery({
    queryKey: discordKeys.guildList(status, pager.cursor),
    queryFn: ({ signal }) => listGuilds({ status, cursor: pager.cursor, limit: 25 }, signal),
    placeholderData: keepPreviousData,
  });
  const authorize = useMutation({
    // Sensitive: the step-up dialog opens when the API asks for it, then the call is retried.
    mutationFn: (g: Guild) => retry(() => authorizeGuild(g.id)),
    onSuccess: (g) => {
      toast.success(t('discord.authorized', { name: g.name }));
      return client.invalidateQueries({ queryKey: discordKeys.guilds });
    },
  });

  async function onAuthorize(g: Guild) {
    const ok = await confirm({
      title: t('discord.authorizeTitle', { name: g.name }),
      description: t('discord.authorizeConfirm'),
      confirmLabel: t('discord.authorize'),
    });
    if (ok) authorize.mutate(g);
  }

  const pending = status === 'pending';
  const columns: Column<Guild>[] = [
    {
      id: 'name',
      header: t('discord.guild'),
      isRowHeader: true,
      cell: (g) => (
        <span className="flex min-w-0 items-center gap-3">
          <GuildIcon guild={g} size="sm" />
          <span className="truncate font-medium text-primary">{g.name}</span>
        </span>
      ),
    },
    pending
      ? {
          id: 'authorize',
          header: t('common.actions'),
          className: 'text-right',
          cell: (g) =>
            canAuthorize && (
              <Button
                size="sm"
                iconLeading={CheckVerified01}
                onPress={() => onAuthorize(g)}
                isLoading={authorize.isPending && authorize.variables?.id === g.id}
              >
                {t('discord.authorize')}
              </Button>
            ),
        }
      : {
          id: 'sync',
          header: t('discord.settings.eventSync'),
          hideBelow: 'sm',
          cell: (g) => (
            <StatusBadge tone={g.event_sync ? 'success' : 'gray'}>
              {g.event_sync ? t('discord.on') : t('discord.off')}
            </StatusBadge>
          ),
        },
  ];
  if (!pending) {
    columns.push({
      id: 'since',
      header: t('discord.authorizedAt'),
      hideBelow: 'md',
      cell: (g) => formatDate(g.authorized_at, i18n.language),
    });
  }

  return (
    <section aria-labelledby={`discord-${status}-title`} className="flex flex-col gap-3">
      <div>
        <h2 id={`discord-${status}-title`} className="font-semibold text-lg text-primary">
          {t(`discord.lists.${status}`)}
        </h2>
        <p className="text-sm text-tertiary">{t(`discord.lists.${status}Lead`)}</p>
      </div>
      {authorize.isError && (
        <ProblemAlert
          error={authorize.error}
          onRetry={() => authorize.variables && onAuthorize(authorize.variables)}
        />
      )}
      <DataTable
        label={t(`discord.lists.${status}`)}
        columns={columns}
        rows={query.data?.items}
        getRowId={(g) => g.id}
        isLoading={query.isPending}
        error={query.error}
        onRetry={() => query.refetch()}
        onRowAction={pending ? undefined : (g) => panel.open({ id: g.id })}
        rowActions={
          pending
            ? undefined
            : (g) => [
                {
                  id: 'open',
                  label: t('discord.open'),
                  onAction: () => panel.open({ id: g.id }),
                },
                ...(canAuthorize
                  ? [
                      {
                        id: 'revoke',
                        label: t('discord.revoke'),
                        destructive: true,
                        onAction: () => revoke.open({ item: g.id }),
                      },
                    ]
                  : []),
              ]
        }
        pagination={pager.props(query.data?.next_cursor)}
        empty={
          <EmptyState
            compact
            icon={Server01}
            title={t(`discord.lists.${status}Empty`)}
            description={pending ? t('discord.lists.pendingHint') : undefined}
          />
        }
      />
    </section>
  );
}
