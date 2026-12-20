import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { DiscordRole } from '../../api/discordTypes';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page } from '../../test/app';
import { renderWithRouter } from '../../test/router';
import { ChannelsTab, groupChannels } from './ChannelsTab';
import { DiscordAdminPage } from './DiscordAdminPage';
import { channels, config, guild, mappings, members, roles } from './fixtures';
import { roleColor } from './queries';
import { blockedReason } from './RoleMappingModal';

afterEach(() => vi.unstubAllGlobals());

const D = '/v1/discord/guilds/g1';
const EDIT = [Permissions.discordGuildRead, Permissions.discordGuildUpdate];

function routes(extra: Record<string, unknown> = {}) {
  return mockApi({
    'GET /v1/discord/config': config,
    'GET /v1/discord/guilds': page([guild]),
    [`GET ${D}`]: guild,
    [`GET ${D}/roles`]: page(roles),
    [`GET ${D}/role-mappings`]: page(mappings),
    [`GET ${D}/channels`]: page(channels),
    [`GET ${D}/members`]: page(members),
    'GET /v1/authz/directory/roles': page([
      { id: 'r1', name: 'Bureau', scope: 'global' },
      { id: 'r2', name: 'Bénévole', scope: 'global' },
    ]),
    ...extra,
  });
}

function open(tab: string, permissions: string[] = EDIT) {
  return renderWithRouter(<DiscordAdminPage />, {
    url: `/app/admin/discord?panel=guild&id=g1&tab=${tab}`,
    permissions,
  });
}

describe('guild slide-out', () => {
  it('toggles event sync and queues a resync', async () => {
    const user = userEvent.setup();
    const api = routes({
      [`PATCH ${D}`]: { ...guild, event_sync: false },
      [`POST ${D}/resync`]: () => new Response(null, { status: 202 }),
    });
    open('settings');
    const panel = await screen.findByRole('dialog', { name: /Atelier Makers/ });
    const toggle = await within(panel).findByRole('switch', {
      name: /Synchronisation des événements/,
    });
    expect(toggle).toBeChecked();
    await user.click(toggle);
    await waitFor(() => expect(api.find(`PATCH ${D}`)).toHaveLength(1));
    expect(api.find(`PATCH ${D}`)[0]?.body).toEqual({ event_sync: false });
    await user.click(within(panel).getByRole('button', { name: 'Resynchroniser' }));
    await waitFor(() => expect(api.find(`POST ${D}/resync`)).toHaveLength(1));
    // Revoking needs the authorize permission.
    expect(within(panel).queryByRole('button', { name: 'Révoquer' })).toBeNull();
  });

  it('is read-only without the update permission', async () => {
    routes();
    open('settings', [Permissions.discordGuildRead]);
    const panel = await screen.findByRole('dialog', { name: /Atelier Makers/ });
    expect(await within(panel).findByRole('switch')).toBeDisabled();
    expect(within(panel).queryByRole('button', { name: 'Resynchroniser' })).toBeNull();
    await userEvent.click(within(panel).getByRole('tab', { name: 'Correspondance des rôles' }));
    expect(await within(panel).findByText('Bureau')).toBeInTheDocument();
    expect(within(panel).queryByRole('button', { name: /Modifier/ })).toBeNull();
  });

  it('edits role mappings with Discord role pickers', async () => {
    const user = userEvent.setup();
    const api = routes({
      [`PUT ${D}/role-mappings/r2`]: mappings[0],
      [`DELETE ${D}/role-mappings/r1`]: noContent,
    });
    open('roles');
    const panel = await screen.findByRole('dialog', { name: /Atelier Makers/ });
    const rows = await within(panel).findAllByRole('listitem');
    expect(rows[0]).toHaveTextContent('BureauMembre');
    expect(rows[1]).toHaveTextContent('BénévoleAucun rôle Discord');

    await user.click(
      within(panel).getByRole('button', { name: 'Modifier la correspondance de Bénévole' }),
    );
    let dialog = await screen.findByRole('dialog', { name: 'Rôles Discord pour « Bénévole »' });
    expect(within(dialog).queryByRole('checkbox', { name: '@everyone' })).toBeNull();
    expect(within(dialog).getByRole('checkbox', { name: 'Admin' })).toBeDisabled();
    expect(within(dialog).getByText('Au-dessus du rôle du bot')).toBeInTheDocument();
    expect(within(dialog).getByText('Géré par une intégration')).toBeInTheDocument();
    expect(within(dialog).getByRole('checkbox', { name: 'Modération' })).toBeDisabled();
    expect(
      within(dialog).getByText("Permissions d'administration ou de modération"),
    ).toBeInTheDocument();
    await user.click(within(dialog).getByRole('checkbox', { name: 'Membre' }));
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find(`PUT ${D}/role-mappings/r2`)).toHaveLength(1));
    expect(api.find(`PUT ${D}/role-mappings/r2`)[0]?.body).toEqual({ discord_role_ids: ['d1'] });
    await waitFor(() => expect(screen.queryByRole('dialog', { name: /Bénévole/ })).toBeNull());

    await user.click(
      within(panel).getByRole('button', { name: 'Modifier la correspondance de Bureau' }),
    );
    dialog = await screen.findByRole('dialog', { name: 'Rôles Discord pour « Bureau »' });
    await user.click(within(dialog).getByRole('checkbox', { name: 'Membre' }));
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find(`DELETE ${D}/role-mappings/r1`)).toHaveLength(1));
  });

  it('lists members with their roles, and searches them', async () => {
    const user = userEvent.setup();
    const api = routes();
    open('members');
    const panel = await screen.findByRole('dialog', { name: /Atelier Makers/ });
    const rows = await within(panel).findAllByRole('listitem');
    expect(rows[0]).toHaveTextContent('Ada');
    expect(rows[0]).toHaveTextContent('Lié');
    expect(rows[0]).toHaveTextContent('@ada');
    // Highest role first.
    expect(rows[0]?.textContent).toMatch(/Admin.*Membre/);
    expect(rows[1]).toHaveTextContent('atelier-bot');
    expect(rows[1]).toHaveTextContent('Bot');
    await user.type(within(panel).getByRole('searchbox'), 'ad');
    await waitFor(() =>
      expect(api.find(`GET ${D}/members`).some((c) => c.query.get('query') === 'ad')).toBe(true),
    );
  });

  it('lists synced events', async () => {
    routes({
      [`GET ${D}/events`]: page([
        {
          intranet_event_id: 'e1',
          discord_event_id: 'de1',
          starts_at: '2027-01-09T13:00:00Z',
          ends_at: '2027-01-09T17:00:00Z',
          synced_at: '2026-12-20T10:00:00Z',
        },
      ]),
      'GET /v1/events/e1': {
        id: 'e1',
        title: 'Atelier soudure',
        starts_at: '2027-01-09T13:00:00Z',
      },
    });
    open('events');
    const panel = await screen.findByRole('dialog', { name: /Atelier Makers/ });
    const link = await within(panel).findByRole('link', { name: 'Atelier soudure' });
    expect(link.getAttribute('href')).toContain('modal=event');
    expect(within(panel).getByText(/9 janv\. 2027.*14:00/)).toBeInTheDocument();
  });
});

describe('channels', () => {
  it('groups channels by category in Discord order', () => {
    expect(
      groupChannels(channels).map((g) => [g.category?.name, g.channels.map((c) => c.name)]),
    ).toEqual([
      [undefined, ['règles']],
      ['Général', ['discussion', 'annonces', 'Vocal']],
    ]);
  });

  it('renders the tree', async () => {
    routes();
    renderWithRouter(<ChannelsTab guildId="g1" />);
    expect(await screen.findByText('Sans catégorie')).toBeInTheDocument();
    expect(screen.getByText('Général')).toBeInTheDocument();
    expect(screen.getByText('annonces')).toBeInTheDocument();
  });
});

describe('helpers', () => {
  it('formats role colours and explains blocked roles', () => {
    expect(roleColor(0)).toBeUndefined();
    expect(roleColor(0xfab60a)).toBe('#fab60a');
    expect(roleColor(0xff)).toBe('#0000ff');
    const [, member, admin, bot, mod] = roles as [
      DiscordRole,
      DiscordRole,
      DiscordRole,
      DiscordRole,
      DiscordRole,
    ];
    expect(blockedReason(member)).toBeUndefined();
    expect(blockedReason(admin)).toBe('above');
    expect(blockedReason(bot)).toBe('managed');
    expect(blockedReason(mod)).toBe('privileged');
    expect(blockedReason({ ...mod, managed: true })).toBe('managed');
  });
});
