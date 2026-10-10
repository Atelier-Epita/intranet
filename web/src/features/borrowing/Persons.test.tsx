import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, page, problem } from '../../test/app';
import { imageFile, removeCamera } from '../../test/camera';
import { sites } from '../../test/fixtures';
import { currentSearch, renderWithRouter } from '../../test/router';
import { person, sheet, stubObjectUrls } from '../../test/stockFixtures';
import { chooseOption } from '../../test/ui';
import { PersonsPage } from './PersonsPage';

beforeEach(() => {
  removeCamera();
});

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

const B = '/v1/borrowing';
const identity = {
  id: 'p1',
  first_name: 'Jean',
  last_name: 'Dupont',
  birth_date: '2001-02-03',
  email: 'jean@example.org',
  phone: '0601020304',
  document_type: 'fr_id_card',
  has_photo: true,
};
const all = [Permissions.personManage, Permissions.identityRead];

function open(url: string, permissions = all) {
  return renderWithRouter(<PersonsPage />, { url, permissions });
}

describe('PersonsPage', () => {
  it('lists persons with search (3 letters) and status filter, then opens one', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      'GET /v1/authz/settings/sites': page(sites),
      [`GET ${B}/persons`]: page([
        person(),
        person({ id: 'p2', display_name: 'Personne externe #a1b2c3', status: 'erased' }),
      ]),
      [`GET ${B}/persons/p1`]: person(),
      [`GET ${B}/sheets`]: page([]),
    });
    const { router } = open('/app/borrowing/people', [Permissions.personManage]);
    const table = await screen.findByRole('grid', { name: 'Personnes externes' });
    expect(
      await within(table).findByRole('rowheader', { name: 'Jean Dupont' }),
    ).toBeInTheDocument();
    expect(within(table).getByText('Effacée')).toBeInTheDocument();
    expect(api.find(`GET ${B}/persons`)[0]?.query.get('status')).toBe('active');
    fireEvent.change(screen.getByRole('searchbox'), { target: { value: 'du' } });
    await chooseOption(user, 'Statut', 'Tous');
    await waitFor(() =>
      expect(api.find(`GET ${B}/persons`).at(-1)?.query.has('status')).toBe(false),
    );
    expect(api.find(`GET ${B}/persons`).some((c) => c.query.has('q'))).toBe(false);
    fireEvent.change(screen.getByRole('searchbox'), { target: { value: 'dup' } });
    await waitFor(() => expect(api.find(`GET ${B}/persons`).at(-1)?.query.get('q')).toBe('dup'));

    await user.click(within(table).getByRole('rowheader', { name: 'Jean Dupont' }));
    const panel = await screen.findByRole('dialog', { name: 'Jean Dupont' });
    expect(currentSearch(router)).toBe('?panel=person&id=p1');
    expect(within(panel).queryByRole('region', { name: 'Identité' })).not.toBeInTheDocument();

    await user.keyboard('{Escape}');
    await user.click(screen.getByRole('button', { name: 'Enregistrer une nouvelle personne' }));
    expect(
      await screen.findByRole('dialog', { name: 'Enregistrer une nouvelle personne' }),
    ).toBeInTheDocument();
  });

  it('asks for a passkey step-up before showing the identity', async () => {
    const user = userEvent.setup();
    mockApi({
      [`GET ${B}/persons`]: page([]),
      [`GET ${B}/persons/p1`]: person(),
      [`GET ${B}/sheets`]: page([]),
      [`GET ${B}/persons/p1/identity`]: problem(403, 'step_up_required'),
    });
    open('/app/borrowing/people?panel=person&id=p1');
    const panel = await screen.findByRole('dialog', { name: 'Jean Dupont' });
    await user.click(await within(panel).findByRole('button', { name: /Afficher\s+Identité/ }));
    expect(
      await within(panel).findByRole('link', { name: "Valider avec une clé d'accès" }),
    ).toBeInTheDocument();
  });

  it('reveals the identity, streams the ID photo without caching and edits contacts', async () => {
    const user = userEvent.setup();
    const { create, revoke } = stubObjectUrls();
    const api = mockApi({
      [`GET ${B}/persons`]: page([]),
      [`GET ${B}/persons/p1`]: person({
        channels: [],
        archive_at: '2026-11-01T00:00:00Z',
        shred_at: '2031-11-01T00:00:00Z',
      }),
      [`GET ${B}/sheets`]: page([sheet({ status: 'returned' })]),
      [`GET ${B}/persons/p1/identity`]: identity,
      [`GET ${B}/persons/p1/photo`]: () =>
        new Response('img', { headers: { 'Content-Type': 'image/webp' } }),
      [`PATCH ${B}/persons/p1`]: person(),
      [`PUT ${B}/persons/p1/photo`]: problem(413, 'payload_too_large'),
    });
    open('/app/borrowing/people?panel=person&id=p1');
    const panel = await screen.findByRole('dialog', { name: 'Jean Dupont' });
    expect(await within(panel).findByText('Rendu')).toBeInTheDocument();
    expect(within(panel).getByText('Aucun')).toBeInTheDocument();
    expect(within(panel).queryByText('Dupont')).not.toBeInTheDocument();
    expect(api.find(`GET ${B}/persons/p1/identity`)).toHaveLength(0);
    await user.click(within(panel).getByRole('button', { name: /Afficher\s+Identité/ }));
    expect(await within(panel).findByText('Dupont')).toBeInTheDocument();
    expect(within(panel).getByText('3 févr. 2001')).toBeInTheDocument();

    await user.click(within(panel).getByRole('button', { name: 'Afficher la photo de la pièce' }));
    const img = await within(panel).findByRole('img', { name: "Photo de la pièce d'identité" });
    expect(create).toHaveBeenCalledTimes(1);
    const init = api.fn.mock.calls.find(([url]) =>
      String(url).endsWith('/photo'),
    )?.[1] as RequestInit;
    expect(init.cache).toBe('no-store');
    fireEvent.load(img);
    expect(revoke).toHaveBeenCalledWith('blob:mock');

    await user.click(within(panel).getByRole('button', { name: 'Corriger le contact' }));
    const dialog = await screen.findByRole('dialog', { name: 'Corriger le contact' });
    await user.clear(within(dialog).getByRole('textbox', { name: 'Téléphone' }));
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() =>
      expect(api.find(`PATCH ${B}/persons/p1`)[0]?.body).toEqual({
        email: 'jean@example.org',
        phone: '',
      }),
    );
    await user.upload(within(panel).getByLabelText('Remplacer la photo de la pièce'), imageFile());
    expect(await within(panel).findByText('Le fichier est trop volumineux.')).toBeInTheDocument();

    await user.click(within(panel).getByRole('button', { name: /Masquer\s+Identité/ }));
    expect(within(panel).queryByText('Dupont')).not.toBeInTheDocument();
  });

  it('reports a failing photo stream', async () => {
    const user = userEvent.setup();
    mockApi({
      [`GET ${B}/persons`]: page([]),
      [`GET ${B}/persons/p1`]: person(),
      [`GET ${B}/sheets`]: page([]),
      [`GET ${B}/persons/p1/identity`]: identity,
      [`GET ${B}/persons/p1/photo`]: problem(404, 'photo_not_found'),
    });
    open('/app/borrowing/people?panel=person&id=p1');
    const panel = await screen.findByRole('dialog', { name: 'Jean Dupont' });
    await user.click(await within(panel).findByRole('button', { name: /Afficher\s+Identité/ }));
    await user.click(
      await within(panel).findByRole('button', { name: 'Afficher la photo de la pièce' }),
    );
    expect(await within(panel).findByText("Aucune photo de pièce d'identité.")).toBeInTheDocument();
  });
});
