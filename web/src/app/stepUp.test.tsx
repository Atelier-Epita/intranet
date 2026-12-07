import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { request } from '../api/client';
import { createI18n } from '../i18n';
import { type ApiCall, mockApi, noContent, problem, renderApp } from '../test/app';
import { mockPasskeys, removePasskeys } from '../test/passkeys';
import { useStepUp, useStepUpRetry } from './stepUp';

afterEach(() => removePasskeys());

const CHALLENGE = 'POST /v1/auth/step-up/challenge';
const VERIFY = 'POST /v1/auth/step-up/verify';
const fr = createI18n('fr');

function Ask({ onResult }: { onResult: (ok: boolean) => void }) {
  const stepUp = useStepUp();
  return (
    <button type="button" onClick={async () => onResult(await stepUp())}>
      Ask
    </button>
  );
}

async function openDialog(onResult = vi.fn()) {
  renderApp(<Ask onResult={onResult} />);
  await userEvent.click(screen.getByRole('button', { name: 'Ask' }));
  const dialog = await screen.findByRole('dialog', { name: 'Valider votre identité' });
  return { dialog, onResult };
}

function webauthn(id = 'su1') {
  return { challenge_id: id, options: { challenge: 'c3U' } };
}

describe('step-up dialog', () => {
  it('confirms the identity with the passkey', async () => {
    const { get } = mockPasskeys();
    const api = mockApi({
      [CHALLENGE]: { methods: ['webauthn', 'totp'], webauthn: webauthn() },
      [VERIFY]: noContent,
    });
    const { dialog, onResult } = await openDialog();
    const passkey = await within(dialog).findByRole('button', { name: "Utiliser ma clé d'accès" });
    await waitFor(() => expect(passkey).toHaveFocus());
    await userEvent.click(passkey);
    await waitFor(() => expect(onResult).toHaveBeenCalledWith(true));
    expect(screen.queryByRole('dialog')).toBeNull();
    // The single-use challenge is not requested again by the post-step-up refresh.
    expect(api.find(CHALLENGE)).toHaveLength(1);
    expect(get).toHaveBeenCalledWith({ publicKey: { challenge: 'c3U' } });
    expect(api.find(VERIFY)[0]?.body).toEqual({
      kind: 'webauthn',
      challenge_id: 'su1',
      credential: { id: 'passkey-1', type: 'public-key' },
    });
  });

  it('rejects a malformed or wrong code, then accepts the right one', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      [CHALLENGE]: { methods: ['totp'] },
      [VERIFY]: (c: ApiCall) =>
        (c.body as { code: string }).code === '123456' ? noContent() : problem(403, 'mfa_invalid'),
    });
    const { dialog, onResult } = await openDialog();
    const code = await within(dialog).findByRole('textbox', { name: /Code de l'application/ });
    await waitFor(() => expect(code).toHaveFocus());
    const submit = within(dialog).getByRole('button', { name: 'Valider le code' });
    await user.type(code, '12');
    await user.click(submit);
    expect(within(dialog).getByText(fr.t('validation.otp'))).toBeInTheDocument();
    expect(api.find(VERIFY)).toHaveLength(0);
    await user.clear(code);
    await user.type(code, '654321');
    await user.click(submit);
    expect(await within(dialog).findByText(fr.t('validation.otp_invalid'))).toBeInTheDocument();
    await waitFor(() => expect(code).toHaveFocus());
    await user.clear(code);
    await user.type(code, '123 456{Enter}');
    await waitFor(() => expect(onResult).toHaveBeenCalledWith(true));
    expect(api.find(VERIFY).map((c) => c.body)).toEqual([
      { kind: 'totp', code: '654321' },
      { kind: 'totp', code: '123456' },
    ]);
  });

  it('explains how to register a second factor when none exists', async () => {
    const user = userEvent.setup();
    mockApi({ [CHALLENGE]: () => problem(409, 'mfa_not_enrolled') });
    const { dialog, onResult } = await openDialog();
    expect(await within(dialog).findByText(fr.t('stepUp.notEnrolled'))).toBeInTheDocument();
    expect(within(dialog).getByRole('link', { name: 'Ajouter un second facteur' })).toHaveAttribute(
      'href',
      '/app/profile?tab=security',
    );
    await user.click(within(dialog).getByRole('button', { name: 'Annuler' }));
    await waitFor(() => expect(onResult).toHaveBeenCalledWith(false));
  });

  it('reports a cancelled prompt, a refused passkey (with a new challenge) and a lockout', async () => {
    const user = userEvent.setup();
    const { get } = mockPasskeys();
    let challenges = 0;
    let renew = () => {};
    const renewed = new Promise<void>((resolve) => {
      renew = resolve;
    });
    const verifyResults = [problem(403, 'mfa_invalid'), problem(429, 'mfa_locked')];
    const api = mockApi({
      [CHALLENGE]: async () => {
        challenges += 1;
        const id = `su${challenges}`;
        if (challenges > 1) await renewed;
        return { methods: ['webauthn'], webauthn: webauthn(id) };
      },
      [VERIFY]: () => verifyResults.shift(),
    });
    const { dialog } = await openDialog();
    const passkey = await within(dialog).findByRole('button', { name: "Utiliser ma clé d'accès" });
    get.mockRejectedValueOnce(new DOMException('cancelled', 'NotAllowedError'));
    await user.click(passkey);
    expect(await within(dialog).findByRole('alert')).toHaveTextContent(fr.t('passkey.cancelled'));
    expect(api.find(VERIFY)).toHaveLength(0);
    await user.click(passkey);
    await waitFor(() =>
      expect(within(dialog).getByRole('alert')).toHaveTextContent(fr.t('passkey.rejected')),
    );
    await waitFor(() => expect(api.find(CHALLENGE)).toHaveLength(2));
    // The consumed challenge cannot be signed again while the new one loads.
    expect(passkey).toBeDisabled();
    renew();
    await waitFor(() => expect(passkey).toBeEnabled());
    await user.click(passkey);
    await waitFor(() =>
      expect(within(dialog).getByRole('alert')).toHaveTextContent(fr.t('problem.mfa_locked')),
    );
    expect(api.find(VERIFY).map((c) => (c.body as { challenge_id: string }).challenge_id)).toEqual([
      'su1',
      'su2',
    ]);
  });

  it('offers to retry when the challenge cannot be loaded', async () => {
    const user = userEvent.setup();
    let fail = true;
    mockApi({
      [CHALLENGE]: () => (fail ? problem(503, 'authz_unavailable') : { methods: ['totp'] }),
    });
    const { dialog } = await openDialog();
    expect(await within(dialog).findByRole('alert')).toHaveTextContent(
      fr.t('problem.authz_unavailable'),
    );
    fail = false;
    await user.click(within(dialog).getByRole('button', { name: 'Réessayer' }));
    expect(
      await within(dialog).findByRole('textbox', { name: /Code de l'application/ }),
    ).toBeInTheDocument();
  });
});

function Guarded({ call }: { call: () => Promise<string> }) {
  const retry = useStepUpRetry();
  const [outcome, setOutcome] = useState('');
  async function run() {
    try {
      setOutcome(await retry(call));
    } catch (err) {
      setOutcome((err as { code?: string }).code ?? 'error');
    }
  }
  return (
    <>
      <button type="button" onClick={() => void run()}>
        Run
      </button>
      <output>{outcome}</output>
    </>
  );
}

describe('useStepUpRetry', () => {
  it('runs the call again once the identity is confirmed, or rethrows when dismissed', async () => {
    const user = userEvent.setup();
    mockApi({
      [CHALLENGE]: { methods: ['totp'] },
      [VERIFY]: noContent,
      'GET /secret': () => problem(403, 'step_up_required'),
    });
    let steppedUp = false;
    const call = vi.fn(async () => (steppedUp ? 'done' : request<string>('/secret')));
    renderApp(<Guarded call={call} />);
    await user.click(screen.getByRole('button', { name: 'Run' }));
    let dialog = await screen.findByRole('dialog', { name: 'Valider votre identité' });
    await user.click(within(dialog).getByRole('button', { name: 'Annuler' }));
    await waitFor(() => expect(screen.getByRole('status')).toHaveTextContent('step_up_required'));
    expect(call).toHaveBeenCalledTimes(1);

    await user.click(screen.getByRole('button', { name: 'Run' }));
    dialog = await screen.findByRole('dialog', { name: 'Valider votre identité' });
    steppedUp = true;
    await user.type(
      await within(dialog).findByRole('textbox', { name: /Code de l'application/ }),
      '123456{Enter}',
    );
    await waitFor(() => expect(screen.getByRole('status')).toHaveTextContent('done'));
    expect(call).toHaveBeenCalledTimes(3);
  });
});
