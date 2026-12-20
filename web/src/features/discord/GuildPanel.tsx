import { useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { getGuild } from '../../api/discord';
import type { Guild } from '../../api/discordTypes';
import { QueryState } from '../../app/QueryState';
import { AppSlideout } from '../../components/overlay/AppSlideout';
import { Tabs, tabPanelProps } from '../../components/Tabs';
import { ChannelsTab } from './ChannelsTab';
import { EventsTab } from './EventsTab';
import { MembersTab } from './MembersTab';
import { discordKeys, GUILD_TABS, type GuildTab, useGuildPanel } from './queries';
import { RoleMappingsTab } from './RoleMappingsTab';
import { SettingsTab } from './SettingsTab';
import { GuildIcon } from './ui';

/** Guild slide-out (`?panel=guild&id=…&tab=…`): settings, role mappings and live browsing. */
export function GuildPanel() {
  const { t } = useTranslation();
  const panel = useGuildPanel();
  const id = panel.id ?? '';
  const query = useQuery({
    queryKey: discordKeys.guild(id),
    queryFn: ({ signal }) => getGuild(id, signal),
    enabled: panel.isOpen && id !== '',
  });
  const guild = query.data;
  return (
    <AppSlideout
      isOpen={panel.isOpen && id !== ''}
      onOpenChange={panel.onOpenChange}
      size="lg"
      title={
        guild ? (
          <span className="flex min-w-0 items-center gap-3">
            <GuildIcon guild={guild} size="sm" />
            <span className="truncate">{guild.name}</span>
          </span>
        ) : (
          t('discord.guild')
        )
      }
    >
      <QueryState query={query} lines={8}>
        {(g) => (
          <GuildTabs
            guild={g}
            tab={panel.get('tab')}
            onTab={(tab) => panel.open({ id: g.id, tab }, { replace: true })}
          />
        )}
      </QueryState>
    </AppSlideout>
  );
}

function GuildTabs({
  guild,
  tab,
  onTab,
}: {
  guild: Guild;
  tab?: string;
  onTab: (tab: GuildTab) => void;
}) {
  const { t } = useTranslation();
  const active = GUILD_TABS.find((k) => k === tab) ?? 'settings';
  const prefix = `guild-${guild.id}`;
  return (
    <>
      <Tabs
        label={t('discord.tabs.label')}
        idPrefix={prefix}
        tabs={GUILD_TABS.map((key) => ({ key, label: t(`discord.tabs.${key}`) }))}
        value={active}
        onChange={onTab}
      />
      <div {...tabPanelProps(prefix, active)} className="outline-hidden">
        {active === 'settings' && <SettingsTab guild={guild} />}
        {active === 'roles' && <RoleMappingsTab guild={guild} />}
        {active === 'channels' && <ChannelsTab guildId={guild.id} />}
        {active === 'members' && <MembersTab guildId={guild.id} />}
        {active === 'events' && <EventsTab guildId={guild.id} />}
      </div>
    </>
  );
}
