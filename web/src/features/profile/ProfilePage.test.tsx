import { configure, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { mockApi, page, problem, renderApp } from '../../test/app';
import { member } from '../../test/fixtures';
import { renderWithRouter } from '../../test/router';
import { LoginHistory } from './LoginHistory';
import { ProfilePage } from './ProfilePage';


configure({ asyncUtilTimeout: 3000 });
afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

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
  'GET /v1/members/statuses': page([]),
  'GET /v1/authz/settings/sites': page([]),
  'GET /v1/notifications/preferences': { types: [] },
  'GET /v1/notifications/webhooks': page([]),
};

describe('ProfilePage', () => {
  it('shows the profile with private fields behind a spoiler', async () => {
    const user = userEvent.setup();
    mockApi(base);
    renderWithRouter(<ProfilePage />);
    expect(await screen.findByText('grace.hopper@atelier.example')).toBeInTheDocument();
    expect(await screen.findByText('Aucune connexion enregistrée.')).toBeInTheDocument();
    expect(screen.getByText('elle')).toBeInTheDocument();
    expect(screen.queryByText('grace@example.org')).toBeNull();
    await user.click(screen.getByRole('button', { name: /Afficher/ }));
    expect(screen.getByText('grace@example.org')).toBeInTheDocument();
    expect(screen.getByText('Aucune connexion enregistrée.')).toBeInTheDocument();
    expect(screen.getByText("Aucune clé d'API.")).toBeInTheDocument();
  });

  it('edits the own profile and sends only changed fields', async () => {
    const user = userEvent.setup();
    const api = mockApi({ ...base, 'PATCH /v1/members/kc-1': member({ id: 'kc-1' }) });
    renderWithRouter(<ProfilePage />);
    await user.click(await screen.findByRole('button', { name: 'Modifier' }));
    const pronouns = await screen.findByRole('textbox', { name: 'Pronoms' });
    await user.clear(pronouns);
    await user.type(pronouns, 'iel');
    await user.click(screen.getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find('PATCH /v1/members/kc-1')).toHaveLength(1));
    expect(api.find('PATCH /v1/members/kc-1')[0]?.body).toEqual({ pronouns: 'iel' });
    expect(await screen.findByRole('button', { name: 'Modifier' })).toBeInTheDocument();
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
    renderWithRouter(<ProfilePage />);
    const button = await screen.findByRole('button', { name: 'Télécharger mes données' });
    await user.click(button);
    await waitFor(() => expect(click).toHaveBeenCalled());
    fail = true;
    await user.click(button);
    expect(await screen.findByRole('alert')).toBeInTheDocument();
  });

  it('shows an error with retry when the profile fails to load', async () => {
    mockApi({ ...base, 'GET /v1/members/me': problem(500, 'internal') });
    renderWithRouter(<ProfilePage />);
    expect(await screen.findByRole('button', { name: /Réessayer/ })).toBeInTheDocument();
  });
});

describe('LoginHistory', () => {
  it('lists logins with outcome badges and paginates', async () => {
    const user = userEvent.setup();
    const api = mockApi({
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
    renderApp(<LoginHistory />);
    const table = await screen.findByRole('table');
    expect(within(table).getByText('192.0.2.1')).toBeInTheDocument();
    expect(within(table).getByText('Firefox')).toBeInTheDocument();
    expect(within(table).getByText('Réussie')).toBeInTheDocument();
    expect(within(table).getByText('Échouée')).toBeInTheDocument();
    expect(api.find('GET /v1/authz/me/logins')[0]?.query.get('limit')).toBe('20');
    await user.click(screen.getByRole('button', { name: /Page suivante/ }));
    await waitFor(() =>
      expect(api.find('GET /v1/authz/me/logins').at(-1)?.query.get('cursor')).toBe('next'),
    );
  });
});
