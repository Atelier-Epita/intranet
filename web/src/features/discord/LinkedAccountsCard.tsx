import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Avatar } from '@ui/base/avatar/avatar';
import { Button } from '@ui/base/buttons/button';
import { Link01, LinkBroken01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { getMyLink, startLink, unlink } from '../../api/discord';
import type { DiscordLink } from '../../api/discordTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { Card } from '../../components/Card';
import { useConfirm } from '../../components/overlay/ConfirmDialog';
import { toast } from '../../components/toast';
import { formatDate } from '../../lib/dates';
import { discordKeys, useDiscordConfig } from './queries';
import { initialsOf } from './ui';

/** Sends the browser to Discord's authorization page (a test seam). */
export const browser = {
  assign: (url: string) => window.location.assign(url),
};

/** "Linked accounts" card of the profile; hidden while the integration is disabled. */
export function LinkedAccountsCard() {
  const { t } = useTranslation();
  const config = useDiscordConfig();
  if (!config.data?.enabled) return null;
  return (
    <Card title={t('discord.link.title')} description={t('discord.link.lead')}>
      <DiscordLinkSection />
    </Card>
  );
}

function DiscordLinkSection() {
  const query = useQuery({
    queryKey: discordKeys.link,
    queryFn: ({ signal }) => getMyLink(signal),
  });
  return <QueryState query={query}>{(link) => <LinkState link={link} />}</QueryState>;
}

function LinkState({ link }: { link: DiscordLink }) {
  const { t, i18n } = useTranslation();
  const client = useQueryClient();
  const confirm = useConfirm();
  const start = useMutation({
    mutationFn: startLink,
    onSuccess: ({ authorize_url }) => browser.assign(authorize_url),
  });
  const remove = useMutation({
    mutationFn: unlink,
    onSuccess: () => {
      toast.success(t('discord.link.unlinked'));
      return client.invalidateQueries({ queryKey: discordKeys.link });
    },
  });

  async function onUnlink() {
    const ok = await confirm({
      title: t('discord.link.unlink'),
      description: t('discord.link.unlinkConfirm'),
      confirmLabel: t('discord.link.unlink'),
      destructive: true,
    });
    if (ok) remove.mutate();
  }

  const name = link.username ?? t('discord.link.unknownUser');
  return (
    <div className="flex flex-col gap-4">
      {link.linked ? (
        <div className="flex flex-wrap items-center gap-3">
          <Avatar
            size="md"
            src={link.avatar_url || undefined}
            alt={name}
            initials={initialsOf(name)}
          />
          <div className="min-w-0 flex-1 basis-40">
            <p className="truncate font-medium text-primary text-sm">{name}</p>
            <p className="text-sm text-tertiary">
              {link.linked_at
                ? t('discord.link.linkedSince', { date: formatDate(link.linked_at, i18n.language) })
                : t('discord.link.linked')}
            </p>
          </div>
          <Button
            color="secondary-destructive"
            size="sm"
            iconLeading={LinkBroken01}
            isLoading={remove.isPending}
            showTextWhileLoading
            onPress={onUnlink}
          >
            {t('discord.link.unlink')}
          </Button>
        </div>
      ) : (
        <div className="flex flex-wrap items-center gap-3">
          <p className="min-w-0 flex-1 basis-48 text-sm text-tertiary">
            {t('discord.link.notLinked')}
          </p>
          <Button
            size="sm"
            iconLeading={Link01}
            isLoading={start.isPending}
            showTextWhileLoading
            onPress={() => start.mutate()}
          >
            {t('discord.link.link')}
          </Button>
        </div>
      )}
      {start.isError && <ProblemAlert error={start.error} />}
      {remove.isError && <ProblemAlert error={remove.error} />}
    </div>
  );
}
