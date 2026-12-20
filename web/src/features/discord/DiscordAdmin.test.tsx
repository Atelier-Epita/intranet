import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { createI18n } from '../../i18n';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page, problem } from '../../test/app';
import { currentSearch, renderWithRouter } from '../../test/router';
import { DiscordAdminPage } from './DiscordAdminPage';
import { config, guild, pendingGuild } from './fixtures';

afterEach(() => vi.unstubAllGlobals());

const fr = createI18n('fr');
const D = '/v1/discord';
const ALL = [
  Permissions.discordGuildRead,
  Permissions.discordGuildAuthorize,
  Permissions.discordGuildUpdate,
];

function stepUpRoutes(onVerified: () => void) {
  return {
    'POST /v1/auth/step-up/challenge': { methods: ['totp'] },
    'POST /v1/auth/step-up/verify': () => {
      onVerified();
      return noContent();
    },
  };
}

async function confirmWithCode(user: ReturnType<typeof userEvent.setup>) {
  const dialog = await screen.findByRole('dialog', { name: 'Valider votre identité' });
  await user.type(within(dialog).getByRole('textbox', { name: /Code de l'application/ }), '123456');
  await user.click(within(dialog).getByRole('button', { name: 'Valider le code' }));
}

const guildRoutes = {
  [`GET ${D}/config`]: config,
  [`GET ${D}/guilds`]: (c: { query: URLSearchParams }) =>
    page(c.query.get('status') === 'pending' ? [pendingGuild] : [guild]),
  [`GET ${D}/guilds/g1`]: guild,
};

describe('DiscordAdminPage', () => {
  it('explains when the integration is not configured', async () => {
    mockApi({ [`GET ${D}/config`]: { enabled: false, application_id: '', install_url: '' } });
    renderWithRouter(<DiscordAdminPage />, { url: '/app/admin/discord', permissions: ALL });
    expect(await screen.findByText(fr.t('discord.disabled.title'))).toBeInTheDocument();
    expect(screen.queryByRole('link', { name: 'Ajouter à Discord' })).toBeNull();
  });

  it('lists guilds, with the install link and pending guilds only for authorizers', async () => {
    const api = mockApi({ ...guildRoutes, [`GET ${D}/config`]: { ...config, install_url: '' } });
    renderWithRouter(<DiscordAdminPage />, {
      url: '/app/admin/discord',
      permissions: [Permissions.discordGuildRead],
    });
    const table = await screen.findByRole('grid', { name: 'Serveurs autorisés' });
    expect(await within(table).findByText('Atelier Makers')).toBeInTheDocument();
    expect(screen.queryByRole('grid', { name: "En attente d'autorisation" })).toBeNull();
    expect(screen.queryByRole('link', { name: 'Ajouter à Discord' })).toBeNull();
    expect(api.find(`GET ${D}/guilds`).map((c) => c.query.get('status'))).toEqual(['authorized']);
  });

  it('authorizes a pending guild after a step-up', async () => {
    const user = userEvent.setup();
    let steppedUp = false;
    const api = mockApi({
      ...guildRoutes,
      [`POST ${D}/guilds/g2/authorize`]: () =>
        steppedUp ? { ...pendingGuild, status: 'authorized' } : problem(403, 'step_up_required'),
      ...stepUpRoutes(() => {
        steppedUp = true;
      }),
    });
    renderWithRouter(<DiscordAdminPage />, { url: '/app/admin/discord', permissions: ALL });
    expect(await screen.findByRole('link', { name: 'Ajouter à Discord' })).toHaveAttribute(
      'href',
      config.install_url,
    );
    const pending = await screen.findByRole('grid', { name: "En attente d'autorisation" });
    await user.click(await within(pending).findByRole('button', { name: 'Autoriser' }));
    const dialog = await screen.findByRole('dialog', { name: 'Autoriser Club Robotique ?' });
    await user.click(within(dialog).getByRole('button', { name: 'Autoriser' }));
    await confirmWithCode(user);
    await waitFor(() => expect(api.find(`POST ${D}/guilds/g2/authorize`)).toHaveLength(2));
    // The lists are reloaded.
    await waitFor(() => expect(api.find(`GET ${D}/guilds`).length).toBeGreaterThan(2));
  });

  it('revokes a guild from its slide-out, making the bot leave', async () => {
    const user = userEvent.setup();
    const api = mockApi({ ...guildRoutes, [`POST ${D}/guilds/g1/revoke`]: noContent });
    const { router } = renderWithRouter(<DiscordAdminPage />, {
      url: '/app/admin/discord',
      permissions: ALL,
    });
    const table = await screen.findByRole('grid', { name: 'Serveurs autorisés' });
    await user.click(await within(table).findByText('Atelier Makers'));
    const panel = await screen.findByRole('dialog', { name: /Atelier Makers/ });
    expect(currentSearch(router)).toBe('?panel=guild&id=g1');
    await user.click(await within(panel).findByRole('button', { name: 'Révoquer' }));
    const dialog = await screen.findByRole('dialog', { name: 'Révoquer Atelier Makers' });
    expect(currentSearch(router)).toContain('modal=guild-revoke&item=g1');
    await user.click(within(dialog).getByRole('checkbox', { name: /quitter le serveur/ }));
    await user.click(within(dialog).getByRole('button', { name: 'Révoquer' }));
    await waitFor(() => expect(api.find(`POST ${D}/guilds/g1/revoke`)).toHaveLength(1));
    expect(api.find(`POST ${D}/guilds/g1/revoke`)[0]?.body).toEqual({ leave: true });
    await waitFor(() => expect(currentSearch(router)).toBe(''));
  });
});
