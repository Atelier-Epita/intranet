import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { jsonResponse } from '../test/render';
import {
  authorizeGuild,
  completeLink,
  deleteRoleMapping,
  getDiscordConfig,
  getGuild,
  getMyLink,
  listChannels,
  listDiscordRoles,
  listGuilds,
  listMembers,
  listRoleMappings,
  listSyncedEvents,
  putRoleMapping,
  resyncGuild,
  revokeGuild,
  startLink,
  unlink,
  updateGuild,
} from './discord';
import { getPublicEvent } from './public';

const fetchMock = vi.fn<typeof fetch>();

beforeEach(() => {
  vi.stubGlobal('fetch', fetchMock);
  fetchMock.mockImplementation(async () => jsonResponse({ items: [] }));
});

afterEach(() => {
  fetchMock.mockReset();
  vi.unstubAllGlobals();
});

function lastCall(): { url: URL; init: RequestInit } {
  const [url, init] = fetchMock.mock.calls.at(-1) ?? [];
  return { url: new URL(String(url)), init: init ?? {} };
}

const body = () => JSON.parse(String(lastCall().init.body));

describe('discord endpoints', () => {
  it('config and guilds', async () => {
    await getDiscordConfig();
    expect(lastCall().url.pathname).toBe('/v1/discord/config');
    await listGuilds({ status: 'pending', limit: 10, cursor: 'c' });
    expect(lastCall().url.pathname).toBe('/v1/discord/guilds');
    expect(Object.fromEntries(lastCall().url.searchParams)).toEqual({
      status: 'pending',
      limit: '10',
      cursor: 'c',
    });
    await getGuild('1/2');
    expect(lastCall().url.pathname).toBe('/v1/discord/guilds/1%2F2');
    await authorizeGuild('g1');
    expect(lastCall().url.pathname).toBe('/v1/discord/guilds/g1/authorize');
    expect(lastCall().init.method).toBe('POST');
    fetchMock.mockImplementationOnce(async () => new Response(null, { status: 204 }));
    await revokeGuild('g1', true);
    expect(lastCall().url.pathname).toBe('/v1/discord/guilds/g1/revoke');
    expect(body()).toEqual({ leave: true });
    await updateGuild('g1', { event_sync: false });
    expect(lastCall().init.method).toBe('PATCH');
    expect(body()).toEqual({ event_sync: false });
    fetchMock.mockImplementationOnce(async () => new Response(null, { status: 202 }));
    await resyncGuild('g1');
    expect(lastCall().url.pathname).toBe('/v1/discord/guilds/g1/resync');
  });

  it('guild browsing', async () => {
    await listChannels('g1', { limit: 100 });
    expect(lastCall().url.pathname).toBe('/v1/discord/guilds/g1/channels');
    expect(lastCall().url.searchParams.get('limit')).toBe('100');
    await listDiscordRoles('g1');
    expect(lastCall().url.pathname).toBe('/v1/discord/guilds/g1/roles');
    await listMembers('g1', { query: 'ada' });
    expect(lastCall().url.pathname).toBe('/v1/discord/guilds/g1/members');
    expect(lastCall().url.searchParams.get('query')).toBe('ada');
    await listMembers('g1');
    expect(lastCall().url.searchParams.has('query')).toBe(false);
    await listSyncedEvents('g1', { cursor: 'x' });
    expect(lastCall().url.pathname).toBe('/v1/discord/guilds/g1/events');
    expect(lastCall().url.searchParams.get('cursor')).toBe('x');
  });

  it('role mappings', async () => {
    await listRoleMappings('g1');
    expect(lastCall().url.pathname).toBe('/v1/discord/guilds/g1/role-mappings');
    await putRoleMapping('g1', 'r1', ['d1', 'd2']);
    expect(lastCall().init.method).toBe('PUT');
    expect(lastCall().url.pathname).toBe('/v1/discord/guilds/g1/role-mappings/r1');
    expect(body()).toEqual({ discord_role_ids: ['d1', 'd2'] });
    fetchMock.mockImplementationOnce(async () => new Response(null, { status: 204 }));
    await deleteRoleMapping('g1', 'r1');
    expect(lastCall().init.method).toBe('DELETE');
  });

  it('account link', async () => {
    await getMyLink();
    expect(lastCall().url.pathname).toBe('/v1/discord/me/link');
    await startLink();
    expect(lastCall().init.method).toBe('POST');
    await completeLink('code', 'state');
    expect(lastCall().url.pathname).toBe('/v1/discord/me/link/callback');
    expect(body()).toEqual({ code: 'code', state: 'state' });
    fetchMock.mockImplementationOnce(async () => new Response(null, { status: 204 }));
    await unlink();
    expect(lastCall().init.method).toBe('DELETE');
  });

  it('public event', async () => {
    await getPublicEvent('e/1');
    expect(lastCall().url.pathname).toBe('/v1/public/events/e%2F1');
  });
});
