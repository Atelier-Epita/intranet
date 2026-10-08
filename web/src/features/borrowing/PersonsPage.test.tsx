import { fireEvent, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, page, problem, renderApp } from '../../test/app';
import { imageFile, removeCamera } from '../../test/camera';
import { sites } from '../../test/fixtures';
import { person, sheet, stubObjectUrls } from '../../test/stockFixtures';
import { PersonDetailPage } from './PersonDetailPage';
import { PersonsPage } from './PersonsPage';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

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

describe('PersonsPage', () => {
  it('lists persons with search (3 letters) and status filter', async () => {
    const api = mockApi({
      'GET /v1/authz/settings/sites': page(sites),
      [`GET ${B}/persons`]: page([
        person(),
        person({ id: 'p2', display_name: 'Personne externe #a1b2c3', status: 'erased' }),
      ]),
    });
    renderApp(<PersonsPage />, { permissions: [Permissions.personManage] });
    expect(await screen.findByRole('link', { name: 'Jean Dupont' })).toBeInTheDocument();
    expect(screen.getAllByText('Effacée')).toHaveLength(2);
    expect(api.find(`GET ${B}/persons`)[0]?.query.get('status')).toBe('active');
    fireEvent.change(screen.getByRole('searchbox'), { target: { value: 'du' } });
    fireEvent.change(screen.getByLabelText('Statut'), { target: { value: '' } });
    await waitFor(() =>
      expect(api.find(`GET ${B}/persons`).at(-1)?.query.has('status')).toBe(false),
    );
    expect(api.find(`GET ${B}/persons`).some((c) => c.query.has('q'))).toBe(false);
    fireEvent.change(screen.getByRole('searchbox'), { target: { value: 'dup' } });
    await waitFor(() => expect(api.find(`GET ${B}/persons`).at(-1)?.query.get('q')).toBe('dup'));
    expect(screen.getByText('Enregistrer une nouvelle personne')).toBeInTheDocument();
  });
});

describe('PersonDetailPage', () => {
  it('hides the identity without the sensitive permission', async () => {
    mockApi({
      [`GET ${B}/persons/p1`]: person({ channels: [], has_photo: false }),
      [`GET ${B}/sheets`]: page([]),
    });
    renderApp(<PersonDetailPage personId="p1" />, { permissions: [Permissions.personManage] });
    expect(await screen.findByRole('heading', { name: 'Jean Dupont' })).toBeInTheDocument();
    expect(screen.getByText('Aucun')).toBeInTheDocument();
    expect(screen.getByText('Aucune photo')).toBeInTheDocument();
    expect(screen.queryByRole('heading', { name: 'Identité' })).not.toBeInTheDocument();
  });

  it('asks for a passkey step-up before showing the identity', async () => {
    mockApi({
      [`GET ${B}/persons/p1`]: person(),
      [`GET ${B}/sheets`]: page([]),
      [`GET ${B}/persons/p1/identity`]: problem(403, 'step_up_required'),
    });
    renderApp(<PersonDetailPage personId="p1" />, {
      permissions: [Permissions.personManage, Permissions.identityRead],
    });
    await userEvent.click(await screen.findByRole('button', { name: /Afficher\s+Identité/ }));
    expect(
      await screen.findByRole('link', { name: "Valider avec une clé d'accès" }),
    ).toBeInTheDocument();
  });

  it('reveals the identity, streams the ID photo without caching and edits contacts', async () => {
    const { create, revoke } = stubObjectUrls();
    const api = mockApi({
      [`GET ${B}/persons/p1`]: person({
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
    renderApp(<PersonDetailPage personId="p1" />, {
      permissions: [Permissions.personManage, Permissions.identityRead],
    });
    expect(await screen.findByText('Rendu')).toBeInTheDocument();
    expect(screen.queryByText('Dupont')).not.toBeInTheDocument();
    expect(api.find(`GET ${B}/persons/p1/identity`)).toHaveLength(0);
    await userEvent.click(screen.getByRole('button', { name: /Afficher\s+Identité/ }));
    expect(await screen.findByText('Dupont')).toBeInTheDocument();
    expect(screen.getByText('3 févr. 2001')).toBeInTheDocument();

    await userEvent.click(screen.getByRole('button', { name: 'Afficher la photo de la pièce' }));
    const img = await screen.findByRole('img', { name: "Photo de la pièce d'identité" });
    expect(create).toHaveBeenCalledTimes(1);
    const init = api.fn.mock.calls.find(([url]) =>
      String(url).endsWith('/photo'),
    )?.[1] as RequestInit;
    expect(init.cache).toBe('no-store');
    fireEvent.load(img);
    expect(revoke).toHaveBeenCalledWith('blob:mock');

    await userEvent.click(screen.getByText('Corriger le contact ou la photo'));
    await userEvent.clear(screen.getByLabelText('Téléphone'));
    await userEvent.click(screen.getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() =>
      expect(api.find(`PATCH ${B}/persons/p1`)[0]?.body).toEqual({
        email: 'jean@example.org',
        phone: '',
      }),
    );
    await userEvent.upload(screen.getByLabelText('Remplacer la photo de la pièce'), imageFile());
    expect(await screen.findByText('Le fichier est trop volumineux.')).toBeInTheDocument();

    await userEvent.click(screen.getByRole('button', { name: /Masquer\s+Identité/ }));
    expect(screen.queryByText('Dupont')).not.toBeInTheDocument();
  });

  it('reports a failing photo stream', async () => {
    mockApi({
      [`GET ${B}/persons/p1`]: person(),
      [`GET ${B}/sheets`]: page([]),
      [`GET ${B}/persons/p1/identity`]: identity,
      [`GET ${B}/persons/p1/photo`]: problem(404, 'photo_not_found'),
    });
    renderApp(<PersonDetailPage personId="p1" />, {
      permissions: [Permissions.personManage, Permissions.identityRead],
    });
    await userEvent.click(await screen.findByRole('button', { name: /Afficher\s+Identité/ }));
    await userEvent.click(
      await screen.findByRole('button', { name: 'Afficher la photo de la pièce' }),
    );
    expect(await screen.findByText("Aucune photo de pièce d'identité.")).toBeInTheDocument();
  });
});
