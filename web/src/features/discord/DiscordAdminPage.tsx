import { Button } from '@ui/base/buttons/button';
import { LinkExternal01, MessageXSquare } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { EmptyState } from '../../components/EmptyState';
import { Permissions } from '../../lib/permissions';
import { AdminHeader } from '../admin/AdminLayout';
import { GuildPanel } from './GuildPanel';
import { GuildSection } from './GuildSection';
import { useDiscordConfig } from './queries';
import { RevokeGuildModal } from './RevokeGuildModal';

/** Discord administration: authorized and pending guilds, invite link, guild slide-out. */
export function DiscordAdminPage() {
  const { t } = useTranslation();
  const { can } = useSession();
  const config = useDiscordConfig();
  const installUrl = config.data?.enabled ? config.data.install_url : '';
  return (
    <section aria-labelledby="admin-discord-title" data-ui>
      <AdminHeader
        section="discord"
        actions={
          installUrl ? (
            <Button
              href={installUrl}
              target="_blank"
              rel="noopener noreferrer"
              iconTrailing={LinkExternal01}
            >
              {t('discord.install')}
            </Button>
          ) : undefined
        }
      />
      <QueryState query={config} lines={6}>
        {(c) =>
          c.enabled ? (
            <div className="flex flex-col gap-8">
              <GuildSection status="authorized" />
              {can(Permissions.discordGuildAuthorize) && <GuildSection status="pending" />}
              <GuildPanel />
              <RevokeGuildModal />
            </div>
          ) : (
            <EmptyState
              icon={MessageXSquare}
              title={t('discord.disabled.title')}
              description={t('discord.disabled.body')}
            />
          )
        }
      </QueryState>
    </section>
  );
}
