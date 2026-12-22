import { it } from 'vitest';
import { expectRequests } from '../test/endpoints';
import * as api from './discord';

const G = '/v1/discord/guilds';
const LINK = '/v1/discord/me/link';

it('calls the discord endpoints', () =>
  expectRequests([
    [() => api.getDiscordConfig(), 'GET /v1/discord/config'],
    [
      () => api.listGuilds({ status: 'pending', limit: 10, cursor: 'c' }),
      `GET ${G}`,
      undefined,
      { status: 'pending', limit: '10', cursor: 'c' },
    ],
    [() => api.getGuild('1/2'), `GET ${G}/1%2F2`],
    [() => api.authorizeGuild('g1'), `POST ${G}/g1/authorize`],
    [() => api.revokeGuild('g1', true), `POST ${G}/g1/revoke`, { leave: true }],
    [() => api.updateGuild('g1', { event_sync: false }), `PATCH ${G}/g1`, { event_sync: false }],
    [() => api.resyncGuild('g1'), `POST ${G}/g1/resync`],
    [
      () => api.listChannels('g1', { limit: 100 }),
      `GET ${G}/g1/channels`,
      undefined,
      { limit: '100' },
    ],
    [() => api.listDiscordRoles('g1'), `GET ${G}/g1/roles`],
    [
      () => api.listMembers('g1', { query: 'ada' }),
      `GET ${G}/g1/members`,
      undefined,
      { query: 'ada' },
    ],
    [() => api.listMembers('g1'), `GET ${G}/g1/members`],
    [
      () => api.listSyncedEvents('g1', { cursor: 'x' }),
      `GET ${G}/g1/events`,
      undefined,
      { cursor: 'x' },
    ],
    [() => api.listRoleMappings('g1'), `GET ${G}/g1/role-mappings`],
    [
      () => api.putRoleMapping('g1', 'r1', ['d1', 'd2']),
      `PUT ${G}/g1/role-mappings/r1`,
      { discord_role_ids: ['d1', 'd2'] },
    ],
    [() => api.deleteRoleMapping('g1', 'r1'), `DELETE ${G}/g1/role-mappings/r1`],
    [() => api.getMyLink(), `GET ${LINK}`],
    [() => api.startLink(), `POST ${LINK}`],
    [
      () => api.completeLink('code', 'state'),
      `POST ${LINK}/callback`,
      { code: 'code', state: 'state' },
    ],
    [() => api.unlink(), `DELETE ${LINK}`],
  ]));
