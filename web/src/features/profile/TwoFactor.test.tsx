import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it } from 'vitest';
import type { MfaFactor } from '../../api/authzTypes';
import { createI18n } from '../../i18n';
import { type ApiCall, mockApi, noContent, page, problem } from '../../test/app';
import { mockPasskeys, removePasskeys } from '../../test/passkeys';
import { currentSearch, renderWithRouter } from '../../test/router';
import { TwoFactorSection } from './TwoFactorSection';

afterEach(() => removePasskeys());

const M = '/v1/authz/me/mfa';
const fr = createI18n('fr');
const laptop: MfaFactor = {
  id: 'f1',
  kind: 'webauthn',
  name: 'Laptop',
  created_at: '2026-11-01T10:00:00Z',
  last_used_at: '2026-12-01T09:00:00Z',
};
const phone: MfaFactor = {
  id: 'f2',
  kind: 'totp',
  name: 'Phone',
  created_at: '2026-11-02T10:00:00Z',
};
const enrolment = {
  id: 'f3',
  secret: 'JBSWY3DPEHPK3PXP',
  otpauth_uri: 'otpauth://totp/Atelier:ada',
};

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

describe('TwoFactorSection', () => {
  it('lists the factors, and explains when the browser cannot use passkeys', async () => {
    mockApi({ [`GET ${M}`]: page([laptop, phone]) });
    renderWithRouter(<TwoFactorSection />);
    const table = await screen.findByRole('grid', { name: 'Authentification à deux facteurs' });
    expect(await within(table).findByText('Laptop')).toBeInTheDocument();
    expect(within(table).getByText(fr.t('profile.mfa.kinds.webauthn'))).toBeInTheDocument();
    expect(within(table).getByText(fr.t('profile.mfa.kinds.totp'))).toBeInTheDocument();
    expect(within(table).getByText(fr.t('profile.mfa.never'))).toBeInTheDocument();
    expect(
      screen.getByRole('button', { name: "Ajouter une clé d'accès (passkey)" }),
    ).toBeDisabled();
    expect(screen.getByText(fr.t('passkey.unsupported'))).toBeInTheDocument();
  });

  it('shows the empty state', async () => {
    mockPasskeys();
    mockApi({ [`GET ${M}`]: page([]) });
    renderWithRouter(<TwoFactorSection />);
    expect(await screen.findByText(fr.t('profile.mfa.empty'))).toBeInTheDocument();
    expect(screen.getByRole('button', { name: "Ajouter une clé d'accès (passkey)" })).toBeEnabled();
  });

  it('deletes a factor after confirmation and a step-up, then reloads the list', async () => {
    const user = userEvent.setup();
    let steppedUp = false;
    const api = mockApi({
      [`GET ${M}`]: page([laptop, phone]),
      [`DELETE ${M}/f2`]: () => (steppedUp ? noContent() : problem(403, 'step_up_required')),
      ...stepUpRoutes(() => {
        steppedUp = true;
      }),
    });
    renderWithRouter(<TwoFactorSection />);
    const table = await screen.findByRole('grid', { name: 'Authentification à deux facteurs' });
    await within(table).findByText('Phone');
    await user.click(within(table).getAllByRole('button', { name: 'Actions' })[1] as HTMLElement);
    await user.click(await screen.findByRole('menuitem', { name: 'Supprimer' }));
    const confirm = await screen.findByRole('dialog', { name: 'Supprimer' });
    await user.click(within(confirm).getByRole('button', { name: 'Supprimer' }));
    await confirmWithCode(user);
    await waitFor(() => expect(api.find(`DELETE ${M}/f2`)).toHaveLength(2));
    expect(api.find('POST /v1/auth/step-up/verify')[0]?.body).toEqual({
      kind: 'totp',
      code: '123456',
    });
    await waitFor(() => expect(api.find(`GET ${M}`).length).toBeGreaterThan(1));
    expect(screen.queryByRole('alert')).toBeNull();
  });
});

describe('TOTP enrolment', () => {
  it('shows the secret, rejects a wrong code and adds the app', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      [`GET ${M}`]: page([]),
      [`POST ${M}/totp`]: enrolment,
      [`POST ${M}/totp/f3/confirm`]: (c: ApiCall) =>
        (c.body as { code: string }).code === '123456'
          ? phone
          : problem(422, 'validation_failed', { fields: { code: 'invalid' } }),
    });
    const { router } = renderWithRouter(<TwoFactorSection />);
    await user.click(await screen.findByRole('button', { name: 'Ajouter une application TOTP' }));
    const dialog = await screen.findByRole('dialog', { name: 'Nouvelle application TOTP' });
    expect(currentSearch(router)).toBe('?modal=mfa-totp');
    await user.click(within(dialog).getByRole('button', { name: 'Continuer' }));
    expect(within(dialog).getByText(fr.t('validation.required'))).toBeInTheDocument();
    await user.type(within(dialog).getByRole('textbox', { name: /^Nom/ }), 'Phone');
    await user.click(within(dialog).getByRole('button', { name: 'Continuer' }));
    const open = await within(dialog).findByRole('link', {
      name: "Ouvrir dans l'application d'authentification",
    });
    expect(open).toHaveAttribute('href', enrolment.otpauth_uri);
    await user.click(within(dialog).getByRole('button', { name: /Afficher/ }));
    expect(within(dialog).getByText(enrolment.secret)).toBeInTheDocument();
    const code = within(dialog).getByRole('textbox', { name: /Code à 6 chiffres/ });
    await user.type(code, '12');
    await user.click(within(dialog).getByRole('button', { name: 'Valider' }));
    expect(within(dialog).getByText(fr.t('validation.otp'))).toBeInTheDocument();
    await user.clear(code);
    await user.type(code, '000000');
    await user.click(within(dialog).getByRole('button', { name: 'Valider' }));
    expect(await within(dialog).findByText(fr.t('validation.otp_invalid'))).toBeInTheDocument();
    await user.clear(code);
    await user.type(code, '123 456');
    await user.click(within(dialog).getByRole('button', { name: 'Valider' }));
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(api.find(`POST ${M}/totp`)[0]?.body).toEqual({ name: 'Phone' });
    expect(api.find(`POST ${M}/totp/f3/confirm`).map((c) => c.body)).toEqual([
      { code: '000000' },
      { code: '123456' },
    ]);
    await waitFor(() => expect(api.find(`GET ${M}`).length).toBeGreaterThan(1));
  });

  it('starts again from the name when the pending factor expired', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      [`GET ${M}`]: page([]),
      [`POST ${M}/totp`]: enrolment,
      [`POST ${M}/totp/f3/confirm`]: () => problem(404, 'mfa_factor_not_found'),
    });
    renderWithRouter(<TwoFactorSection />, { url: '/?modal=mfa-totp' });
    const dialog = await screen.findByRole('dialog', { name: 'Nouvelle application TOTP' });
    await user.type(within(dialog).getByRole('textbox', { name: /^Nom/ }), 'Phone');
    await user.click(within(dialog).getByRole('button', { name: 'Continuer' }));
    await user.type(
      await within(dialog).findByRole('textbox', { name: /Code à 6 chiffres/ }),
      '123456',
    );
    await user.click(within(dialog).getByRole('button', { name: 'Valider' }));
    expect(await within(dialog).findByRole('alert')).toHaveTextContent(
      fr.t('problem.mfa_factor_not_found'),
    );
    expect(within(dialog).getByRole('textbox', { name: /^Nom/ })).toHaveValue('Phone');
    await user.click(within(dialog).getByRole('button', { name: 'Continuer' }));
    await waitFor(() => expect(api.find(`POST ${M}/totp`)).toHaveLength(2));
    expect(await within(dialog).findByRole('textbox', { name: /Code à 6 chiffres/ })).toHaveValue(
      '',
    );
  });

  it('asks for a step-up with the existing passkey before adding a further factor', async () => {
    const user = userEvent.setup();
    const { get } = mockPasskeys();
    let steppedUp = false;
    const api = mockApi({
      [`GET ${M}`]: page([laptop]),
      [`POST ${M}/totp`]: () => (steppedUp ? enrolment : problem(403, 'step_up_required')),
      'POST /v1/auth/step-up/challenge': {
        methods: ['webauthn', 'totp'],
        webauthn: { challenge_id: 'su1', options: { challenge: 'c3U' } },
      },
      'POST /v1/auth/step-up/verify': () => {
        steppedUp = true;
        return noContent();
      },
    });
    renderWithRouter(<TwoFactorSection />, { url: '/?modal=mfa-totp' });
    const dialog = await screen.findByRole('dialog', { name: 'Nouvelle application TOTP' });
    await user.type(within(dialog).getByRole('textbox', { name: /^Nom/ }), 'Phone');
    await user.click(within(dialog).getByRole('button', { name: 'Continuer' }));
    const stepUp = await screen.findByRole('dialog', { name: 'Valider votre identité' });
    await user.click(
      await within(stepUp).findByRole('button', { name: "Utiliser ma clé d'accès" }),
    );
    expect(await within(dialog).findByRole('textbox', { name: /Code à 6 chiffres/ })).toBeVisible();
    expect(get).toHaveBeenCalledWith({ publicKey: { challenge: 'c3U' } });
    expect(api.find('POST /v1/auth/step-up/verify')[0]?.body).toEqual({
      kind: 'webauthn',
      challenge_id: 'su1',
      credential: { id: 'passkey-1', type: 'public-key' },
    });
    expect(api.find(`POST ${M}/totp`)).toHaveLength(2);
  });
});

describe('Passkey enrolment', () => {
  it('creates the passkey in the browser, recovering from a cancelled prompt', async () => {
    const user = userEvent.setup();
    const { create } = mockPasskeys();
    const options = { challenge: 'Y2g', rp: { name: 'Atelier' } };
    const api = mockApi({
      [`GET ${M}`]: page([]),
      [`POST ${M}/webauthn/begin`]: { challenge_id: 'ch1', options },
      [`POST ${M}/webauthn/finish`]: laptop,
    });
    renderWithRouter(<TwoFactorSection />);
    await user.click(
      await screen.findByRole('button', { name: "Ajouter une clé d'accès (passkey)" }),
    );
    const dialog = await screen.findByRole('dialog', { name: "Nouvelle clé d'accès" });
    create.mockRejectedValueOnce(new DOMException('cancelled', 'NotAllowedError'));
    await user.type(within(dialog).getByRole('textbox', { name: /^Nom/ }), 'Laptop');
    await user.click(within(dialog).getByRole('button', { name: "Créer la clé d'accès" }));
    expect(await within(dialog).findByRole('alert')).toHaveTextContent(fr.t('passkey.cancelled'));
    await user.click(within(dialog).getByRole('button', { name: "Créer la clé d'accès" }));
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(create).toHaveBeenLastCalledWith({ publicKey: options });
    expect(api.find(`POST ${M}/webauthn/begin`).map((c) => c.body)).toEqual([
      { name: 'Laptop' },
      { name: 'Laptop' },
    ]);
    expect(api.find(`POST ${M}/webauthn/finish`)[0]?.body).toEqual({
      challenge_id: 'ch1',
      credential: { id: 'new-passkey', type: 'public-key' },
    });
  });

  it('reports a passkey refused by the server', async () => {
    const user = userEvent.setup();
    mockPasskeys();
    mockApi({
      [`GET ${M}`]: page([]),
      [`POST ${M}/webauthn/begin`]: { challenge_id: 'ch1', options: {} },
      [`POST ${M}/webauthn/finish`]: () =>
        problem(422, 'validation_failed', { fields: { credential: 'invalid' } }),
    });
    renderWithRouter(<TwoFactorSection />, { url: '/?modal=mfa-passkey' });
    const dialog = await screen.findByRole('dialog', { name: "Nouvelle clé d'accès" });
    await user.type(within(dialog).getByRole('textbox', { name: /^Nom/ }), 'Laptop');
    await user.click(within(dialog).getByRole('button', { name: "Créer la clé d'accès" }));
    expect(await within(dialog).findByRole('alert')).toHaveTextContent(fr.t('passkey.rejected'));
  });
});
