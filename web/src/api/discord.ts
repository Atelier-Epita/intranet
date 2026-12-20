import { pageQuery, request } from './client';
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
import type { Page, PageParams } from './types';

const BASE = '/v1/discord';
const enc = encodeURIComponent;

type Signal = AbortSignal | undefined;

const guildPath = (id: string) => `${BASE}/guilds/${enc(id)}`;

/** Whether the integration is configured, and the bot invite link. */
export function getDiscordConfig(signal?: Signal): Promise<DiscordConfig> {
  return request(`${BASE}/config`, { signal });
}

/** Guilds the caller may read (`authorized`), or awaiting authorization (`pending`). */
export function listGuilds(
  params: PageParams & { status: GuildStatus },
  signal?: Signal,
): Promise<Page<Guild>> {
  return request(`${BASE}/guilds`, {
    query: { status: params.status, ...pageQuery(params) },
    signal,
  });
}

export function getGuild(id: string, signal?: Signal): Promise<Guild> {
  return request(guildPath(id), { signal });
}

/** Authorizes a pending guild (sensitive: step-up). */
export function authorizeGuild(id: string): Promise<Guild> {
  return request(`${guildPath(id)}/authorize`, { method: 'POST' });
}

/** Revokes a guild, removing the managed roles and events; `leave` also makes the bot leave. */
export function revokeGuild(id: string, leave: boolean): Promise<void> {
  return request(`${guildPath(id)}/revoke`, { method: 'POST', body: { leave } });
}

export function updateGuild(id: string, patch: GuildPatch): Promise<Guild> {
  return request(guildPath(id), { method: 'PATCH', body: patch });
}

/** Queues a full role and event reconcile of the guild. */
export function resyncGuild(id: string): Promise<void> {
  return request(`${guildPath(id)}/resync`, { method: 'POST' });
}

export function listChannels(id: string, params: PageParams = {}, signal?: Signal) {
  return request<Page<Channel>>(`${guildPath(id)}/channels`, { query: pageQuery(params), signal });
}

export function listDiscordRoles(id: string, params: PageParams = {}, signal?: Signal) {
  return request<Page<DiscordRole>>(`${guildPath(id)}/roles`, {
    query: pageQuery(params),
    signal,
  });
}

/** Guild members, looked up live from Discord. */
export function listMembers(
  id: string,
  params: PageParams & { query?: string } = {},
  signal?: Signal,
) {
  return request<Page<DiscordMember>>(`${guildPath(id)}/members`, {
    query: { query: params.query, ...pageQuery(params) },
    signal,
  });
}

export function listRoleMappings(id: string, params: PageParams = {}, signal?: Signal) {
  return request<Page<RoleMapping>>(`${guildPath(id)}/role-mappings`, {
    query: pageQuery(params),
    signal,
  });
}

/** Replaces the Discord roles given to holders of an intranet role (422 if one is not assignable). */
export function putRoleMapping(
  id: string,
  intranetRoleId: string,
  discordRoleIds: string[],
): Promise<RoleMapping> {
  return request(`${guildPath(id)}/role-mappings/${enc(intranetRoleId)}`, {
    method: 'PUT',
    body: { discord_role_ids: discordRoleIds },
  });
}

export function deleteRoleMapping(id: string, intranetRoleId: string): Promise<void> {
  return request(`${guildPath(id)}/role-mappings/${enc(intranetRoleId)}`, { method: 'DELETE' });
}

export function listSyncedEvents(id: string, params: PageParams = {}, signal?: Signal) {
  return request<Page<SyncedEvent>>(`${guildPath(id)}/events`, {
    query: pageQuery(params),
    signal,
  });
}

/** The caller's Discord account link. */
export function getMyLink(signal?: Signal): Promise<DiscordLink> {
  return request(`${BASE}/me/link`, { signal });
}

/** Starts the account linking: the Discord authorization page to open. */
export function startLink(): Promise<{ authorize_url: string }> {
  return request(`${BASE}/me/link`, { method: 'POST' });
}

/** Completes the account linking with the code and state Discord redirected with. */
export function completeLink(code: string, state: string): Promise<DiscordLink> {
  return request(`${BASE}/me/link/callback`, { method: 'POST', body: { code, state } });
}

export function unlink(): Promise<void> {
  return request(`${BASE}/me/link`, { method: 'DELETE' });
}
