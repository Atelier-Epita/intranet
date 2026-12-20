import type {
  Channel,
  DiscordMember,
  DiscordRole,
  Guild,
  RoleMapping,
} from '../../api/discordTypes';

/** Test data of the Discord feature. */
export const config = {
  enabled: true,
  application_id: 'app1',
  install_url: 'https://discord.com/oauth2/authorize?client_id=app1',
};

export const guild: Guild = {
  id: 'g1',
  name: 'Atelier Makers',
  icon_url: '',
  status: 'authorized',
  event_sync: true,
  authorized_at: '2026-12-01T10:00:00Z',
  bot_top_role_position: 5,
};

export const pendingGuild: Guild = {
  ...guild,
  id: 'g2',
  name: 'Club Robotique',
  status: 'pending',
  event_sync: false,
  authorized_at: undefined,
};

export const roles: DiscordRole[] = [
  {
    id: 'g1',
    name: '@everyone',
    color: 0,
    position: 0,
    managed: false,
    privileged: false,
    assignable: false,
  },
  {
    id: 'd1',
    name: 'Membre',
    color: 0xfab60a,
    position: 2,
    managed: false,
    privileged: false,
    assignable: true,
  },
  {
    id: 'd2',
    name: 'Admin',
    color: 0xff0000,
    position: 9,
    managed: false,
    privileged: false,
    assignable: false,
  },
  {
    id: 'd3',
    name: 'Carl-bot',
    color: 0,
    position: 3,
    managed: true,
    privileged: false,
    assignable: false,
  },
  {
    id: 'd4',
    name: 'Modération',
    color: 0,
    position: 1,
    managed: false,
    privileged: true,
    assignable: false,
  },
];

export const mappings: RoleMapping[] = [
  { intranet_role_id: 'r1', discord_role_ids: ['d1'], updated_at: '2026-12-01T10:00:00Z' },
];

export const channels: Channel[] = [
  { id: 'c1', name: 'Général', type: 'category', parent_id: '', position: 1 },
  { id: 'c2', name: 'annonces', type: 'announcement', parent_id: 'c1', position: 2 },
  { id: 'c3', name: 'discussion', type: 'text', parent_id: 'c1', position: 1 },
  { id: 'c4', name: 'règles', type: 'text', parent_id: '', position: 0 },
  { id: 'c5', name: 'Vocal', type: 'voice', parent_id: 'c1', position: 3 },
];

export const members: DiscordMember[] = [
  {
    user_id: 'u1',
    username: 'ada',
    display_name: 'Ada',
    avatar_url: '',
    role_ids: ['d1', 'd2'],
    bot: false,
    linked: true,
  },
  {
    user_id: 'u2',
    username: 'atelier-bot',
    display_name: '',
    avatar_url: '',
    role_ids: [],
    bot: true,
    linked: false,
  },
];
