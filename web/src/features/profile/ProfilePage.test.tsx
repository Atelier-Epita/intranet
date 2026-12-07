import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { createI18n } from '../../i18n';
import { Permissions } from '../../lib/permissions';
import { mockApi, page, problem } from '../../test/app';
import { member } from '../../test/fixtures';
import { currentSearch, renderWithRouter } from '../../test/router';
import { ProfilePage, parseProfileSearch } from './ProfilePage';

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

const fr = createI18n('fr');

const me = member({
  id: 'kc-1',
  pronouns: 'elle',
  locale: 'en',
  private: { personal_email: 'grace@example.org', phone: '+33 6 00 00 00 00' },
});

const base = {
  'GET /v1/members/me': me,
  'GET /v1/authz/me/api-keys': page([]),
  'GET /v1/authz/me/logins': page([]),
  'GET /v1/authz/me/mfa': page([]),
  'GET /v1/members/statuses': page([]),
  'GET /v1/authz/settings/sites': page([]),
  'GET /v1/notifications/preferences': { types: [] },
  'GET /v1/notifications/webhooks': page([]),
  'GET /v1/events/me/calendar-token': () => problem(404, 'not_found'),
};

describe('ProfilePage', () => {
  it('parses its search', () => {
    expect(parseProfileSearch({ tab: 'security', modal: 'x' })).toEqual({
      tab: 'security',
      modal: 'x',
    });
    expect(parseProfileSearch({ tab: 'nope' })).toEqual({ tab: undefined, modal: undefined });
  });

  it('shows the profile with private fields behind a spoiler and switches tabs', async () => {
    const user = userEvent.setup();
    mockApi(base);
    const { router } = renderWithRouter(<ProfilePage />, {
      url: '/app/profile',
      permissions: [Permissions.eventsRead],
    });
    expect(await screen.findByText('grace.hopper@atelier.example')).toBeInTheDocument();
    expect(screen.getByText('elle')).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: 'Mon agenda personnel' })).toBeVisible();
    expect(screen.queryByText('grace@example.org')).toBeNull();
    await user.click(screen.getByRole('button', { name: /Afficher/ }));
    expect(screen.getByText('grace@example.org')).toBeInTheDocument();
    await user.click(screen.getByRole('tab', { name: 'Sécurité' }));
    expect(await screen.findByText('Aucune connexion enregistrée.')).toBeInTheDocument();
    expect(screen.getByText("Aucune clé d'API.")).toBeInTheDocument();
    expect(await screen.findByText(fr.t('profile.mfa.empty'))).toBeInTheDocument();
    expect(currentSearch(router)).toBe('?tab=security');
  });

  it('opens the notifications tab from the legacy anchor', async () => {
    mockApi(base);
    renderWithRouter(<ProfilePage />, { url: '/app/profile#notifications' });
    expect(await screen.findByRole('tab', { name: 'Notifications' })).toHaveAttribute(
      'aria-selected',
      'true',
    );
    expect(await screen.findByText('Aucun webhook.')).toBeInTheDocument();
  });

  it('edits the own profile in a modal and sends only changed fields', async () => {
    const user = userEvent.setup();
    const api = mockApi({ ...base, 'PATCH /v1/members/kc-1': member({ id: 'kc-1' }) });
    renderWithRouter(<ProfilePage />, { url: '/app/profile' });
    await user.click(await screen.findByRole('button', { name: 'Modifier' }));
    const dialog = await screen.findByRole('dialog', { name: 'Modifier le profil' });
    const pronouns = within(dialog).getByRole('textbox', { name: 'Pronoms' });
    await user.clear(pronouns);
    await user.type(pronouns, 'iel');
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find('PATCH /v1/members/kc-1')).toHaveLength(1));
    expect(api.find('PATCH /v1/members/kc-1')[0]?.body).toEqual({ pronouns: 'iel' });
  });

  it('downloads the GDPR export and reports failures', async () => {
    const user = userEvent.setup();
    vi.stubGlobal(
      'URL',
      Object.assign(URL, { createObjectURL: vi.fn(() => 'blob:x'), revokeObjectURL: vi.fn() }),
    );
    const click = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {});
    let fail = false;
    mockApi({
      ...base,
      'GET /v1/members/me/export': () =>
        fail ? problem(500, 'internal') : new Response('{}', { status: 200 }),
    });
    renderWithRouter(<ProfilePage />, { url: '/app/profile' });
    const button = await screen.findByRole('button', { name: 'Télécharger mes données' });
    await user.click(button);
    await waitFor(() => expect(click).toHaveBeenCalled());
    fail = true;
    await user.click(button);
    expect(await screen.findByRole('alert')).toBeInTheDocument();
  });

  it('shows an error with retry when the profile fails to load', async () => {
    mockApi({ ...base, 'GET /v1/members/me': problem(500, 'internal') });
    renderWithRouter(<ProfilePage />, { url: '/app/profile' });
    expect(await screen.findByRole('button', { name: /Réessayer/ })).toBeInTheDocument();
  });
});

describe('LoginHistory', () => {
  it('lists logins with outcome badges and paginates', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...base,
      'GET /v1/authz/me/logins': (call: { query: URLSearchParams }) =>
        call.query.get('cursor')
          ? page([{ id: 'l3', user_id: 'kc-1', time: '2026-01-01T08:00:00Z', outcome: 'success' }])
          : page(
              [
                {
                  id: 'l1',
                  user_id: 'kc-1',
                  time: '2026-02-01T08:00:00Z',
                  outcome: 'success',
                  ip: '192.0.2.1',
                  user_agent: 'Firefox',
                },
                { id: 'l2', user_id: 'kc-1', time: '2026-01-31T08:00:00Z', outcome: 'failure' },
              ],
              'next',
            ),
    });
    renderWithRouter(<ProfilePage />, { url: '/app/profile?tab=security' });
    const table = await screen.findByRole('grid', { name: 'Historique de connexion' });
    expect(await within(table).findByText('192.0.2.1')).toBeInTheDocument();
    expect(within(table).getByText('Firefox')).toBeInTheDocument();
    expect(within(table).getByText('Réussie')).toBeInTheDocument();
    expect(within(table).getByText('Échouée')).toBeInTheDocument();
    expect(api.find('GET /v1/authz/me/logins')[0]?.query.get('limit')).toBe('20');
    const pagers = screen.getAllByRole('button', { name: /Page suivante/ });
    await user.click(pagers.at(-1) as HTMLElement);
    await waitFor(() =>
      expect(api.find('GET /v1/authz/me/logins').at(-1)?.query.get('cursor')).toBe('next'),
    );
  });
});
