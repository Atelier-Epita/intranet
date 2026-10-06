import { configure, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { type ApiCall, mockApi, noContent, page, problem, renderApp } from '../../test/app';
import { apiKey, catalog, sites } from '../../test/fixtures';
import { parseCidrs } from './ApiKeyForm';
import { ApiKeysSection } from './ApiKeysSection';

configure({ asyncUtilTimeout: 3000 });
afterEach(() => vi.unstubAllGlobals());

const base = {
  'GET /v1/authz/me/api-keys': page([apiKey()]),
  'GET /v1/authz/permissions': page(catalog),
  'GET /v1/authz/settings/sites': page(sites),
};

describe('parseCidrs', () => {
  it('splits lines and commas and validates each range', () => {
    expect(parseCidrs(' 192.0.2.0/24,\n2001:db8::/32\n')).toEqual({
      cidrs: ['192.0.2.0/24', '2001:db8::/32'],
    });
    expect(parseCidrs('nope').error).toBe('invalid_cidr');
    expect(parseCidrs(Array(51).fill('10.0.0.0/8').join('\n')).error).toBe('max');
  });
});

describe('ApiKeysSection', () => {
  it('validates, creates a key limited to own permissions and shows the secret once', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...base,
      'POST /v1/authz/me/api-keys': (call: ApiCall) => ({
        ...apiKey({ id: 'k9', name: 'Bot' }),
        key: 'atl_secret_value',
        body: call.body,
      }),
    });
    renderApp(<ApiKeysSection />, { permissions: ['inventory.item.read'] });
    expect(await screen.findByText('CI')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Nouvelle clé' }));

    await user.type(screen.getByLabelText('Adresses IP autorisées'), 'bad');
    await user.click(screen.getByRole('button', { name: 'Créer la clé' }));
    expect(screen.getByText('Ce champ est obligatoire.')).toBeInTheDocument();
    expect(screen.getByText(/Plage d'adresses invalide/)).toBeInTheDocument();
    expect(api.find('POST /v1/authz/me/api-keys')).toHaveLength(0);

    await user.type(screen.getByLabelText(/^Nom/), 'Bot');
    await user.clear(screen.getByLabelText('Adresses IP autorisées'));
    await user.type(screen.getByLabelText('Adresses IP autorisées'), '192.0.2.0/24');
    const perm = await screen.findByLabelText('Permission');
    expect(screen.queryByRole('option', { name: /members.member.read/ })).toBeNull();
    await user.selectOptions(perm, 'inventory.item.read');
    await user.click(screen.getByRole('button', { name: 'Ajouter' }));
    await user.click(screen.getByRole('button', { name: 'Créer la clé' }));

    await waitFor(() => expect(api.find('POST /v1/authz/me/api-keys')).toHaveLength(1));
    expect(api.find('POST /v1/authz/me/api-keys')[0]?.body).toEqual({
      name: 'Bot',
      grants: [{ permission: 'inventory.item.read', resource: 'atl:inventory:*:item/*' }],
      allowed_cidrs: ['192.0.2.0/24'],
    });
    expect(await screen.findByText('Clé « Bot » :')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: /Afficher/ }));
    expect(screen.getByText('atl_secret_value')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: "J'ai copié la clé" }));
    expect(screen.queryByText('atl_secret_value')).toBeNull();
  });

  it('rejects a past expiry and maps server field errors', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...base,
      'POST /v1/authz/me/api-keys': problem(400, 'validation_failed', {
        fields: { expires_at: 'past' },
      }),
    });
    renderApp(<ApiKeysSection />);
    await user.click(await screen.findByRole('button', { name: 'Nouvelle clé' }));
    await user.type(screen.getByLabelText(/^Nom/), 'Bot');
    const expiry = screen.getByLabelText('Expiration');
    await user.type(expiry, '2001-01-01');
    await user.click(screen.getByRole('button', { name: 'Créer la clé' }));
    expect(screen.getByText('La date doit être dans le futur.')).toBeInTheDocument();
    await user.clear(expiry);
    await user.type(expiry, '2999-01-01');
    await user.click(screen.getByRole('button', { name: 'Créer la clé' }));
    await waitFor(() => expect(api.find('POST /v1/authz/me/api-keys')).toHaveLength(1));
    expect(await screen.findByText('La date doit être dans le futur.')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Annuler' }));
    expect(screen.queryByRole('button', { name: 'Créer la clé' })).toBeNull();
  });

  it('rotates and revokes keys after confirmation', async () => {
    const user = userEvent.setup();
    let revokeFails = false;
    const api = mockApi({
      ...base,
      'POST /v1/authz/me/api-keys/k1/rotate': { ...apiKey(), key: 'atl_rotated' },
      'DELETE /v1/authz/me/api-keys/k1': () =>
        revokeFails ? problem(403, 'step_up_required') : noContent(),
    });
    renderApp(<ApiKeysSection />);
    await user.click(await screen.findByRole('button', { name: 'Renouveler' }));
    await user.click(screen.getByRole('button', { name: 'Confirmer : Renouveler' }));
    expect(await screen.findByText('Clé « CI » :')).toBeInTheDocument();
    expect(api.find('POST /v1/authz/me/api-keys/k1/rotate')).toHaveLength(1);

    revokeFails = true;
    await user.click(screen.getByRole('button', { name: 'Révoquer' }));
    await user.click(screen.getByRole('button', { name: 'Confirmer : Révoquer' }));
    expect(
      await screen.findByRole('link', { name: "Valider avec une clé d'accès" }),
    ).toBeInTheDocument();
    expect(api.find('DELETE /v1/authz/me/api-keys/k1')).toHaveLength(1);
  });
});
