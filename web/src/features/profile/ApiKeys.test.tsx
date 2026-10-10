import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { type ApiCall, mockApi, page, problem } from '../../test/app';
import { typeDate } from '../../test/fields';
import { apiKey, catalog, sites } from '../../test/fixtures';
import { currentSearch, renderWithRouter } from '../../test/router';
import { ApiKeysSection } from './ApiKeysSection';

afterEach(() => vi.unstubAllGlobals());

const base = {
  'GET /v1/authz/me/api-keys': page([apiKey()]),
  'GET /v1/authz/permissions': page(catalog),
  'GET /v1/authz/settings/sites': page(sites),
};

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
    const { router } = renderWithRouter(<ApiKeysSection />, {
      permissions: ['inventory.item.read'],
    });
    expect(await screen.findByText('CI')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Nouvelle clé' }));
    const dialog = await screen.findByRole('dialog', { name: 'Nouvelle clé' });
    expect(currentSearch(router)).toBe('?modal=api-key-new');
    const cidrs = within(dialog).getByRole('textbox', { name: 'Adresses IP autorisées' });
    await user.type(cidrs, 'bad');
    await user.click(within(dialog).getByRole('button', { name: 'Créer la clé' }));
    expect(within(dialog).getByText('Ce champ est obligatoire.')).toBeInTheDocument();
    expect(within(dialog).getByText(/Plage d'adresses invalide/)).toBeInTheDocument();
    expect(api.find('POST /v1/authz/me/api-keys')).toHaveLength(0);
    await user.type(within(dialog).getByRole('textbox', { name: /^Nom/ }), 'Bot');
    await user.clear(cidrs);
    await user.type(cidrs, '192.0.2.0/24');
    await user.click(await within(dialog).findByRole('button', { name: 'Ajouter une permission' }));
    const add = await screen.findByRole('dialog', { name: 'Ajouter une permission' });
    await user.click(within(add).getByRole('button', { name: /Permission/ }));
    expect(screen.queryByRole('option', { name: /members.member.read/ })).toBeNull();
    await user.click(await screen.findByRole('option', { name: /inventory.item.read/ }));
    await user.click(within(add).getByRole('button', { name: 'Ajouter' }));
    await user.click(within(dialog).getByRole('button', { name: 'Créer la clé' }));
    await waitFor(() => expect(api.find('POST /v1/authz/me/api-keys')).toHaveLength(1));
    expect(api.find('POST /v1/authz/me/api-keys')[0]?.body).toEqual({
      name: 'Bot',
      grants: [{ permission: 'inventory.item.read', resource: 'atl:inventory:*:item/*' }],
      allowed_cidrs: ['192.0.2.0/24'],
    });
    const secret = await screen.findByRole('dialog', { name: "Clé d'API" });
    await user.click(within(secret).getByRole('button', { name: /Afficher/ }));
    expect(within(secret).getByText('atl_secret_value')).toBeInTheDocument();
    await user.click(within(secret).getByRole('button', { name: "J'ai copié la clé" }));
    await waitFor(() => expect(screen.queryByText('atl_secret_value')).toBeNull());
  });

  it('rejects a past expiry and maps the server expiry error', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...base,
      'POST /v1/authz/me/api-keys': problem(400, 'validation_failed', {
        fields: { expires_at: 'past' },
      }),
    });
    renderWithRouter(<ApiKeysSection />, { url: '/?modal=api-key-new' });
    const dialog = await screen.findByRole('dialog', { name: 'Nouvelle clé' });
    await user.type(within(dialog).getByRole('textbox', { name: /^Nom/ }), 'Bot');
    await typeDate(user, /Expiration/, '2001-01-01');
    await user.click(within(dialog).getByRole('button', { name: 'Créer la clé' }));
    expect(within(dialog).getByText('La date doit être dans le futur.')).toBeInTheDocument();
    await typeDate(user, /Expiration/, '2999-01-01');
    await user.click(within(dialog).getByRole('button', { name: 'Créer la clé' }));
    await waitFor(() => expect(api.find('POST /v1/authz/me/api-keys')).toHaveLength(1));
    expect(await within(dialog).findByText('La date doit être dans le futur.')).toBeVisible();
  });

  it('rotates and revokes keys after confirmation, with step-up', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...base,
      'POST /v1/authz/me/api-keys/k1/rotate': { ...apiKey(), key: 'atl_rotated' },
      'DELETE /v1/authz/me/api-keys/k1': () => problem(403, 'step_up_required'),
    });
    renderWithRouter(<ApiKeysSection />);
    await user.click(await screen.findByRole('button', { name: 'Actions' }));
    await user.click(await screen.findByRole('menuitem', { name: 'Renouveler' }));
    await user.click(
      within(await screen.findByRole('dialog', { name: 'Renouveler' })).getByRole('button', {
        name: 'Renouveler',
      }),
    );
    expect(await screen.findByRole('dialog', { name: "Clé d'API" })).toBeInTheDocument();
    expect(api.find('POST /v1/authz/me/api-keys/k1/rotate')).toHaveLength(1);
    await user.click(screen.getByRole('button', { name: "J'ai copié la clé" }));

    await user.click(await screen.findByRole('button', { name: 'Actions' }));
    await user.click(await screen.findByRole('menuitem', { name: 'Révoquer' }));
    await user.click(
      within(await screen.findByRole('dialog', { name: 'Révoquer' })).getByRole('button', {
        name: 'Révoquer',
      }),
    );
    expect(
      await screen.findByRole('link', { name: "Valider avec une clé d'accès" }),
    ).toBeInTheDocument();
    expect(api.find('DELETE /v1/authz/me/api-keys/k1')).toHaveLength(1);
  });
});
