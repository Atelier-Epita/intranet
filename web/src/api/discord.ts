import { enc, http, listPage, type Signal } from './client';
import type {
  Channel,
  DiscordConfig,
  DiscordLink,
  DiscordMember,
  DiscordRole,
  Guild,
  GuildPatch,
  GuildStatus,
  RoleMapping,
  SyncedEvent,
} from './discordTypes';
import type { PageParams } from './types';

const BASE = '/v1/discord';

const guildPath = (id: string) => `${BASE}/guilds/${enc(id)}`;

/** Whether the integration is configured, and the bot invite link. */
export const getDiscordConfig = (signal?: Signal) =>
  http.get<DiscordConfig>(`${BASE}/config`, signal);

/** Guilds the caller may read (`authorized`), or awaiting authorization (`pending`). */
export const listGuilds = (params: PageParams & { status: GuildStatus }, signal?: Signal) =>
  listPage<Guild>(`${BASE}/guilds`, params, signal);

export const getGuild = (id: string, signal?: Signal) => http.get<Guild>(guildPath(id), signal);

/** Authorizes a pending guild (sensitive: step-up). */
export const authorizeGuild = (id: string) => http.post<Guild>(`${guildPath(id)}/authorize`);

/** Revokes a guild, removing the managed roles and events; `leave` also makes the bot leave. */
export const revokeGuild = (id: string, leave: boolean) =>
  http.post<void>(`${guildPath(id)}/revoke`, { leave });

export const updateGuild = (id: string, patch: GuildPatch) =>
  http.patch<Guild>(guildPath(id), patch);

/** Queues a full role and event reconcile of the guild. */
export const resyncGuild = (id: string) => http.post<void>(`${guildPath(id)}/resync`);

export const listChannels = (id: string, params: PageParams = {}, signal?: Signal) =>
  listPage<Channel>(`${guildPath(id)}/channels`, params, signal);

export const listDiscordRoles = (id: string, params: PageParams = {}, signal?: Signal) =>
  listPage<DiscordRole>(`${guildPath(id)}/roles`, params, signal);

/** Guild members, looked up live from Discord. */
export const listMembers = (
  id: string,
  params: PageParams & { query?: string } = {},
  signal?: Signal,
) => listPage<DiscordMember>(`${guildPath(id)}/members`, params, signal);

export const listRoleMappings = (id: string, params: PageParams = {}, signal?: Signal) =>
  listPage<RoleMapping>(`${guildPath(id)}/role-mappings`, params, signal);

/** Replaces the Discord roles given to holders of an intranet role (422 if one is not assignable). */
export const putRoleMapping = (id: string, intranetRoleId: string, discordRoleIds: string[]) =>
  http.put<RoleMapping>(`${guildPath(id)}/role-mappings/${enc(intranetRoleId)}`, {
    discord_role_ids: discordRoleIds,
  });

export const deleteRoleMapping = (id: string, intranetRoleId: string) =>
  http.delete(`${guildPath(id)}/role-mappings/${enc(intranetRoleId)}`);

export const listSyncedEvents = (id: string, params: PageParams = {}, signal?: Signal) =>
  listPage<SyncedEvent>(`${guildPath(id)}/events`, params, signal);

/** The caller's Discord account link. */
export const getMyLink = (signal?: Signal) => http.get<DiscordLink>(`${BASE}/me/link`, signal);

/** Starts the account linking: the Discord authorization page to open. */
export const startLink = () => http.post<{ authorize_url: string }>(`${BASE}/me/link`);

/** Completes the account linking with the code and state Discord redirected with. */
export const completeLink = (code: string, state: string) =>
  http.post<DiscordLink>(`${BASE}/me/link/callback`, { code, state });

export const unlink = () => http.delete(`${BASE}/me/link`);
