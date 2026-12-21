import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { Member } from '../../api/memberTypes';
import { mockApi, page, problem } from '../../test/app';
import { member } from '../../test/fixtures';
import { renderWithRouter } from '../../test/router';
import { config } from '../discord/fixtures';
import { OnboardingGate } from './OnboardingGate';

afterEach(() => {
  vi.unstubAllGlobals();
  sessionStorage.clear();
});

const me = (over: Partial<Member> = {}) =>
  member({ id: 'kc-1', onboarding_required: true, private: {}, ...over });

function setup(routes: Record<string, unknown> = {}, url = '/app') {
  const api = mockApi({
    'GET /v1/members/me': me(),
    'GET /v1/discord/config': { ...config, enabled: false },
    'GET /v1/authz/me/mfa': page([]),
    ...routes,
  });
  renderWithRouter(
    <OnboardingGate>
      <p>contenu</p>
    </OnboardingGate>,
    { url },
  );
  return api;
}

const title = { name: "Bienvenue à l'Atelier" };

describe('OnboardingGate', () => {
  it.each([
    ['completed', me({ onboarding_required: undefined })],
    ['unavailable', () => problem(503, 'unavailable')],
  ])('shows the app when the profile is %s', async (_, response) => {
    const api = setup({ 'GET /v1/members/me': response });
    await waitFor(() => expect(api.find('GET /v1/members/me')).toHaveLength(1));
    expect(await screen.findByText('contenu')).toBeVisible();
    expect(screen.queryByRole('heading', title)).toBeNull();
  });

  it('lets the Discord redirect complete', async () => {
    const api = setup({}, '/app/profile/discord/callback');
    await waitFor(() => expect(api.find('GET /v1/members/me')).toHaveLength(1));
    expect(await screen.findByText('contenu')).toBeVisible();
  });

  it('saves the profile, then asks to link Discord', async () => {
    const user = userEvent.setup();
    const filled = me({ private: { personal_email: 'g@x.org', phone: '0102030405' } });
    const api = setup({
      'GET /v1/members/me': filled,
      'GET /v1/discord/config': config,
      'GET /v1/discord/me/link': { linked: false },
      'PUT /v1/members/me/onboarding': filled,
    });
    await user.click(await screen.findByRole('button', { name: 'Continuer' }, { timeout: 5000 }));
    expect(await screen.findByRole('button', { name: 'Lier mon compte Discord' })).toBeVisible();
    expect(api.find('PUT /v1/members/me/onboarding')[0]?.body).toMatchObject({ draft: true });
    expect(sessionStorage.getItem('onboarding-discord')).toBe('kc-1');
    await user.click(screen.getByRole('button', { name: 'Retour' }));
    expect(await screen.findByRole('button', { name: 'Continuer' })).toBeVisible();
    expect(sessionStorage.getItem('onboarding-discord')).toBeNull();
  });

  it('finishes by itself when coming back from Discord', async () => {
    sessionStorage.setItem('onboarding-discord', 'kc-1');
    const api = setup({
      'GET /v1/members/me': me({ private: { personal_email: 'g@x.org', phone: '0102030405' } }),
      'GET /v1/discord/config': config,
      'GET /v1/discord/me/link': { linked: true, username: 'grace' },
      'PUT /v1/members/me/onboarding': me({ onboarding_required: undefined }),
    });
    await waitFor(() => expect(api.find('PUT /v1/members/me/onboarding')).toHaveLength(1), {
      timeout: 5000,
    });
    expect(await screen.findByText('contenu')).toBeVisible();
    expect(api.find('PUT /v1/members/me/onboarding')[0]?.body).toEqual({
      first_name: 'Grace',
      last_name: 'Hopper',
      personal_email: 'g@x.org',
      phone: '0102030405',
    });
    expect(sessionStorage.getItem('onboarding-discord')).toBeNull();
  });

  it('skips Discord when its service is down', async () => {
    setup({
      'GET /v1/discord/config': config,
      'GET /v1/discord/me/link': () => problem(503, 'unavailable'),
    });
    expect(
      await screen.findByRole('button', { name: 'Terminer' }, { timeout: 5000 }),
    ).toBeVisible();
  });

  it('requires the contact fields, uploads the photo, saves and opens the app', async () => {
    const user = userEvent.setup();
    const api = setup({
      'POST /v1/files': { id: 'f1' },
      'GET /v1/files/f1/url': { url: 'https://s3/f1' },
      'PUT /v1/members/me/onboarding': me({ onboarding_required: undefined }),
    });
    const submit = await screen.findByRole('button', { name: 'Terminer' }, { timeout: 5000 });
    expect(screen.queryByText('contenu')).toBeNull();
    await user.click(submit);
    expect(api.find('PUT /v1/members/me/onboarding')).toHaveLength(0);
    expect(screen.getByLabelText(/E-mail personnel/)).toHaveAttribute('aria-invalid', 'true');

    const file = document.querySelector<HTMLInputElement>('input[type="file"]');
    if (!file) throw new Error('no file input');
    await user.upload(file, new File(['x'], 'moi.png', { type: 'image/png' }));
    await waitFor(() => expect(api.find('GET /v1/files/f1/url')).toHaveLength(1));
    const form = api.find('POST /v1/files')[0]?.body as FormData;
    expect(form.get('owner')).toBe('atl:members:*:member/kc-1');

    await user.type(screen.getByLabelText(/E-mail personnel/), 'grace@example.org');
    await user.type(screen.getByLabelText(/Téléphone/), '0102030405');
    await user.click(submit);
    expect(await screen.findByText('contenu')).toBeVisible();
    expect(api.find('PUT /v1/members/me/onboarding')[0]?.body).toEqual({
      first_name: 'Grace',
      last_name: 'Hopper',
      personal_email: 'grace@example.org',
      phone: '0102030405',
      avatar_key: 'f1',
    });
  });
});
