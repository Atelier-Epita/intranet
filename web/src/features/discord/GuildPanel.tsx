import { useTranslation } from 'react-i18next';
import { getGuild } from '../../api/discord';
import type { Guild } from '../../api/discordTypes';
import { DocSlideout } from '../../components/overlay/DocSlideout';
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
  return (
    <DocSlideout
      panel={panel}
      queryKey={discordKeys.guild}
      load={getGuild}
      title={(guild) =>
        guild ? (
          <span className="flex min-w-0 items-center gap-3">
            <GuildIcon guild={guild} />
            <span className="truncate">{guild.name}</span>
          </span>
        ) : (
          t('discord.guild')
        )
      }
    >
      {(guild) => (
        <GuildTabs
          guild={guild}
          tab={panel.get('tab')}
          onTab={(tab) => panel.open({ id: guild.id, tab }, { replace: true })}
        />
      )}
    </DocSlideout>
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
