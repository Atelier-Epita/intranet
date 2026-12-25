import { Calendar } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { listSyncedEvents } from '../../api/discord';
import type { SyncedEvent } from '../../api/discordTypes';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { formatDateTime } from '../../lib/dates';
import { usePagedList } from '../../lib/usePagedList';
import { ResourceLink } from '../hovercard/HoverCard';
import { discordKeys } from './queries';

/** Public events currently published on the guild (next occurrence of each). */
export function EventsTab({ guildId }: { guildId: string }) {
  const { t, i18n } = useTranslation();
  const list = usePagedList(discordKeys.events(guildId), {}, (params, signal) =>
    listSyncedEvents(guildId, params, signal),
  );
  const date = (iso: string) => formatDateTime(iso, i18n.language);
  const columns: Column<SyncedEvent>[] = [
    {
      id: 'event',
      header: t('discord.events.event'),
      isRowHeader: true,
      cell: (e) => <ResourceLink kind="event" id={e.intranet_event_id} />,
    },
    {
      id: 'when',
      header: t('discord.events.when'),
      cell: (e) => t('discord.events.range', { start: date(e.starts_at), end: date(e.ends_at) }),
    },
    {
      id: 'synced',
      header: t('discord.events.synced'),
      hideBelow: 'md',
      cell: (e) => date(e.synced_at),
    },
  ];
  return (
    <div className="flex flex-col gap-4">
      <p className="text-tertiary text-sm">{t('discord.events.lead')}</p>
      <DataTable
        label={t('discord.tabs.events')}
        columns={columns}
        {...list}
        getRowId={(e) => e.discord_event_id}
        empty={<EmptyState compact icon={Calendar} title={t('discord.events.empty')} />}
      />
    </div>
  );
}
