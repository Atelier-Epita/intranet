import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { mockApi, noContent, problem } from '../../test/app';
import { renderWithRouter } from '../../test/router';
import { config } from './fixtures';
import { LinkCallbackPage, parseLinkCallbackSearch } from './LinkCallbackPage';
import { browser, LinkedAccountsCard } from './LinkedAccountsCard';

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

const L = '/v1/discord/me/link';

describe('LinkedAccountsCard', () => {
  it('is hidden while the integration is disabled', async () => {
    const api = mockApi({ 'GET /v1/discord/config': { ...config, enabled: false } });
    renderWithRouter(<LinkedAccountsCard />);
    await waitFor(() => expect(api.find('GET /v1/discord/config')).toHaveLength(1));
    expect(screen.queryByText('Comptes liés')).toBeNull();
    expect(api.find(`GET ${L}`)).toHaveLength(0);
  });

  it('starts the Discord authorization', async () => {
    const assign = vi.spyOn(browser, 'assign').mockImplementation(() => {});
    mockApi({
      'GET /v1/discord/config': config,
      [`GET ${L}`]: { linked: false },
      [`POST ${L}`]: { authorize_url: 'https://discord.com/oauth2/authorize?state=s' },
    });
    renderWithRouter(<LinkedAccountsCard />);
    expect(await screen.findByText('Aucun compte Discord lié.')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Lier mon compte Discord' }));
    await waitFor(() =>
      expect(assign).toHaveBeenCalledWith('https://discord.com/oauth2/authorize?state=s'),
    );
  });

  it('shows the linked account and unlinks it after confirmation', async () => {
    const user = userEvent.setup();
    let linked = true;
    const api = mockApi({
      'GET /v1/discord/config': config,
      [`GET ${L}`]: () =>
        linked
          ? { linked: true, username: 'ada', avatar_url: '', linked_at: '2026-12-01T10:00:00Z' }
          : { linked: false },
      [`DELETE ${L}`]: () => {
        linked = false;
        return noContent();
      },
    });
    renderWithRouter(<LinkedAccountsCard />);
    expect(await screen.findByText('ada')).toBeInTheDocument();
    expect(screen.getByText(/Lié depuis le/)).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Délier' }));
    const dialog = await screen.findByRole('dialog', { name: 'Délier' });
    await user.click(within(dialog).getByRole('button', { name: 'Délier' }));
    await waitFor(() => expect(api.find(`DELETE ${L}`)).toHaveLength(1));
    expect(await screen.findByText('Aucun compte Discord lié.')).toBeInTheDocument();
  });
});

describe('LinkCallbackPage', () => {
  it('keeps only the expected parameters', () => {
    expect(parseLinkCallbackSearch({ code: 'c', state: 's', extra: 'x', error: '' })).toEqual({
      code: 'c',
      state: 's',
      error: undefined,
    });
  });

  it('posts the code once and returns to the profile', async () => {
    const api = mockApi({ [`POST ${L}/callback`]: { linked: true, username: 'ada' } });
    const { router } = renderWithRouter(<LinkCallbackPage search={{ code: 'c', state: 's' }} />, {
      url: '/app/profile/discord/callback?code=c&state=s',
    });
    await waitFor(() => expect(router.state.location.pathname).toBe('/app/profile'));
    expect(api.find(`POST ${L}/callback`)).toHaveLength(1);
    expect(api.find(`POST ${L}/callback`)[0]?.body).toEqual({ code: 'c', state: 's' });
    expect(router.state.location.searchStr).toBe('');
  });

  it('returns to the profile without posting on a denied or failed authorization', async () => {
    const api = mockApi({ [`POST ${L}/callback`]: () => problem(400, 'invalid_state') });
    const denied = renderWithRouter(<LinkCallbackPage search={{ error: 'access_denied' }} />, {
      url: '/app/profile/discord/callback?error=access_denied',
    });
    await waitFor(() => expect(denied.router.state.location.pathname).toBe('/app/profile'));
    expect(api.find(`POST ${L}/callback`)).toHaveLength(0);
    denied.unmount();

    const failed = renderWithRouter(<LinkCallbackPage search={{ code: 'c', state: 'bad' }} />, {
      url: '/app/profile/discord/callback?code=c&state=bad',
    });
    await waitFor(() => expect(failed.router.state.location.pathname).toBe('/app/profile'));
    expect(api.find(`POST ${L}/callback`)).toHaveLength(1);
  });
});
