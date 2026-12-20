import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { RefreshCw01, Trash01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { resyncGuild, updateGuild } from '../../api/discord';
import type { Guild } from '../../api/discordTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { DetailList } from '../../components/DetailList';
import { ToggleField } from '../../components/form/fields';
import { StatusBadge } from '../../components/StatusBadge';
import { toast } from '../../components/toast';
import { formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { discordKeys, useRevokeModal } from './queries';

/** Guild settings: event sync switch, manual resync and revocation. */
export function SettingsTab({ guild }: { guild: Guild }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const revoke = useRevokeModal();
  const canUpdate = can(Permissions.discordGuildUpdate);
  const patch = useMutation({
    mutationFn: (eventSync: boolean) => updateGuild(guild.id, { event_sync: eventSync }),
    onSuccess: (g) => {
      client.setQueryData(discordKeys.guild(g.id), g);
      toast.success(t('common.saved'));
      return client.invalidateQueries({ queryKey: discordKeys.guilds });
    },
  });
  const resync = useMutation({
    mutationFn: () => resyncGuild(guild.id),
    onSuccess: () => toast.success(t('discord.settings.resyncQueued')),
  });

  return (
    <div className="flex flex-col gap-6">
      <DetailList
        items={[
          {
            label: t('discord.status'),
            value: <StatusBadge tone="success">{t('discord.statuses.authorized')}</StatusBadge>,
          },
          {
            label: t('discord.authorizedAt'),
            value: guild.authorized_at && formatDateTime(guild.authorized_at, i18n.language),
          },
        ]}
      />
      <ToggleField
        label={t('discord.settings.eventSync')}
        hint={t('discord.settings.eventSyncHint')}
        checked={patch.isPending ? Boolean(patch.variables) : guild.event_sync}
        onChange={(on) => patch.mutate(on)}
        isDisabled={!canUpdate || patch.isPending}
      />
      {patch.isError && <ProblemAlert error={patch.error} />}
      {canUpdate && (
        <div className="flex flex-col items-start gap-2">
          <Button
            color="secondary"
            size="sm"
            iconLeading={RefreshCw01}
            isLoading={resync.isPending}
            showTextWhileLoading
            onPress={() => resync.mutate()}
          >
            {t('discord.settings.resync')}
          </Button>
          <p className="text-sm text-tertiary">{t('discord.settings.resyncHint')}</p>
          {resync.isError && <ProblemAlert error={resync.error} />}
        </div>
      )}
      {can(Permissions.discordGuildAuthorize) && (
        <section
          aria-labelledby={`guild-${guild.id}-danger`}
          className="flex flex-col items-start gap-2 border-secondary border-t pt-5"
        >
          <h3 id={`guild-${guild.id}-danger`} className="font-semibold text-primary text-sm">
            {t('discord.revoke')}
          </h3>
          <p className="text-sm text-tertiary">{t('discord.revokeConfirm')}</p>
          <Button
            color="secondary-destructive"
            size="sm"
            iconLeading={Trash01}
            onPress={() => revoke.open({ item: guild.id })}
          >
            {t('discord.revoke')}
          </Button>
        </section>
      )}
    </div>
  );
}
