import { useQuery } from '@tanstack/react-query';
import {
  Announcement01,
  Hash01,
  MessageTextSquare01,
  Microphone01,
  VolumeMax,
} from '@untitledui/icons';
import type { FC } from 'react';
import { useTranslation } from 'react-i18next';
import { listChannels } from '../../api/discord';
import type { Channel, ChannelType } from '../../api/discordTypes';
import { QueryState } from '../../app/QueryState';
import { EmptyState } from '../../components/EmptyState';
import { discordKeys, fetchAll } from './queries';

const ICONS: Record<Exclude<ChannelType, 'category'>, FC<{ className?: string }>> = {
  text: Hash01,
  voice: VolumeMax,
  announcement: Announcement01,
  stage: Microphone01,
  forum: MessageTextSquare01,
  other: Hash01,
};

export interface ChannelGroup {
  category?: Channel;
  channels: Channel[];
}

const byPosition = (a: Channel, b: Channel) =>
  a.position - b.position || a.name.localeCompare(b.name);

/** Channels grouped under their category (uncategorised first), in Discord order. */
export function groupChannels(channels: Channel[]): ChannelGroup[] {
  const categories = channels.filter((c) => c.type === 'category').sort(byPosition);
  const known = new Set(categories.map((c) => c.id));
  const loose = channels.filter((c) => c.type !== 'category' && !known.has(c.parent_id));
  const groups: ChannelGroup[] = loose.length ? [{ channels: loose.sort(byPosition) }] : [];
  for (const category of categories) {
    groups.push({
      category,
      channels: channels.filter((c) => c.parent_id === category.id).sort(byPosition),
    });
  }
  return groups;
}

/** Read-only channel tree of a guild. */
export function ChannelsTab({ guildId }: { guildId: string }) {
  const { t } = useTranslation();
  const query = useQuery({
    queryKey: discordKeys.channels(guildId),
    queryFn: ({ signal }) => fetchAll((p, s) => listChannels(guildId, p, s), signal),
  });
  return (
    <QueryState query={query} lines={8}>
      {(channels) =>
        channels.length === 0 ? (
          <EmptyState compact icon={Hash01} title={t('discord.channels.empty')} />
        ) : (
          <div className="flex flex-col gap-5">
            {groupChannels(channels).map((group) => (
              <section key={group.category?.id ?? 'none'} className="flex flex-col gap-1">
                <h3 className="text-quaternary text-xs font-semibold tracking-wide uppercase">
                  {group.category?.name ?? t('discord.channels.uncategorised')}
                </h3>
                {group.channels.length === 0 ? (
                  <p className="text-tertiary text-sm">{t('discord.channels.emptyCategory')}</p>
                ) : (
                  <ul className="flex flex-col">
                    {group.channels.map((c) => (
                      <ChannelRow key={c.id} channel={c} />
                    ))}
                  </ul>
                )}
              </section>
            ))}
          </div>
        )
      }
    </QueryState>
  );
}

function ChannelRow({ channel }: { channel: Channel }) {
  const { t } = useTranslation();
  const Icon = ICONS[channel.type === 'category' ? 'other' : channel.type];
  return (
    <li className="text-secondary flex min-w-0 items-center gap-2 rounded-md px-2 py-1.5 text-sm">
      <Icon className="text-fg-quaternary size-4 shrink-0" aria-hidden="true" />
      <span className="truncate">{channel.name}</span>
      <span className="sr-only">({t(`discord.channels.types.${channel.type}`)})</span>
    </li>
  );
}
