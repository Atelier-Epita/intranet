import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, page, problem, renderApp } from '../../test/app';
import { member, sites, statuses } from '../../test/fixtures';
import { MembersPage } from './MembersPage';
import { statusLabel } from './queries';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

const base = {
  'GET /v1/members/statuses': page(statuses),
  'GET /v1/authz/settings/sites': page(sites),
};

const all = [
  Permissions.membersRead,
  Permissions.membersCreate,
  Permissions.membersExport,
  Permissions.membersUpdate,
  Permissions.membersDelete,
];

describe('MembersPage', () => {
  it('lists members with statuses, poles and pagination', async () => {
    const api = mockApi({
      ...base,
      'GET /v1/members': (c: { query: URLSearchParams }) =>
        c.query.get('cursor')
          ? page([member({ id: 'm2', display_name: '', first_name: 'Alan', last_name: 'Turing' })])
          : page([member({ deleted_at: '2026-01-01T00:00:00Z' })], 'c2'),
    });
    renderApp(<MembersPage />, { permissions: [Permissions.membersRead] });
    expect(await screen.findByRole('link', { name: 'Grace Hopper' })).toBeInTheDocument();
    expect(screen.getByText('Départ en cours')).toBeInTheDocument();
    expect(await screen.findByRole('cell', { name: 'Actif' })).toBeInTheDocument();
    expect(screen.getByRole('cell', { name: 'Tech' })).toBeInTheDocument();
    expect(screen.queryByRole('link', { name: 'Nouveau membre' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Exporter (CSV)' })).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: /Page suivante/ }));
    expect(await screen.findByRole('link', { name: 'Alan Turing' })).toBeInTheDocument();
    expect(api.find('GET /v1/members').at(-1)?.query.get('cursor')).toBe('c2');
  });

  it('shows the empty state and the load error with retry', async () => {
    let fail = true;
    mockApi({
      ...base,
      'GET /v1/members': () => (fail ? problem(500, 'internal') : page([])),
    });
    renderApp(<MembersPage />, { permissions: [Permissions.membersRead] });
    const retry = await screen.findByRole('button', { name: 'Réessayer' });
    fail = false;
    await userEvent.click(retry);
    expect(
      await screen.findByText('Aucun membre ne correspond à ces critères.'),
    ).toBeInTheDocument();
  });

  it('debounces the search (2 characters minimum) and applies filters', async () => {
    const api = mockApi({ ...base, 'GET /v1/members': page([member()]) });
    renderApp(<MembersPage />, { permissions: [Permissions.membersRead] });
    await screen.findByRole('link', { name: 'Grace Hopper' });
    const search = screen.getByRole('searchbox');
    fireEvent.change(search, { target: { value: 'g' } });
    await new Promise((r) => setTimeout(r, 400));
    expect(api.find('GET /v1/members').some((c) => c.query.has('q'))).toBe(false);
    fireEvent.change(search, { target: { value: 'gra' } });
    await waitFor(() => expect(api.find('GET /v1/members').at(-1)?.query.get('q')).toBe('gra'));
    await screen.findByRole('option', { name: 'Bureau' });
    fireEvent.change(screen.getByLabelText('Statut'), { target: { value: 'bureau' } });
    fireEvent.change(screen.getByLabelText('Pôle'), { target: { value: 'velo' } });
    fireEvent.change(screen.getByLabelText('Site'), { target: { value: 'lyon' } });
    await waitFor(() => {
      const q = api.find('GET /v1/members').at(-1)?.query;
      expect([q?.get('status'), q?.get('pole'), q?.get('site')]).toEqual([
        'bureau',
        'velo',
        'lyon',
      ]);
    });
    fireEvent.change(screen.getByLabelText('Statut'), { target: { value: '' } });
    await waitFor(() =>
      expect(api.find('GET /v1/members').at(-1)?.query.has('status')).toBe(false),
    );
  });

  it('exports the filtered list as CSV and reports export errors', async () => {
    const createObjectURL = vi.fn(() => 'blob:x');
    vi.stubGlobal('URL', Object.assign(URL, { createObjectURL, revokeObjectURL: vi.fn() }));
    const click = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {});
    let fail = false;
    const api = mockApi({
      ...base,
      'GET /v1/members': page([member()]),
      'GET /v1/members/export.csv': () =>
        fail
          ? problem(403, 'step_up_required')
          : new Response('id\n', {
              headers: { 'Content-Disposition': 'attachment; filename="export.csv"' },
            }),
    });
    renderApp(<MembersPage />, { permissions: all });
    await userEvent.click(await screen.findByRole('button', { name: 'Exporter (CSV)' }));
    await waitFor(() => expect(click).toHaveBeenCalled());
    expect(api.find('GET /v1/members/export.csv')).toHaveLength(1);
    fail = true;
    await userEvent.click(screen.getByRole('button', { name: 'Exporter (CSV)' }));
    expect(
      await screen.findByRole('link', { name: "Valider avec une clé d'accès" }),
    ).toBeInTheDocument();
  });

  it('opens and closes the import panel', async () => {
    mockApi({ ...base, 'GET /v1/members': page([]) });
    renderApp(<MembersPage />, { permissions: all });
    const toggle = await screen.findByRole('button', { name: 'Importer (CSV)' });
    await userEvent.click(toggle);
    expect(screen.getByRole('heading', { name: 'Import CSV' })).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Fermer' }));
    expect(screen.queryByRole('heading', { name: 'Import CSV' })).not.toBeInTheDocument();
  });
});

describe('selection and bulk actions', () => {
  const members = [member(), member({ id: 'm2', display_name: 'Alan Turing' })];

  it('selects the page and applies a status change, listing failures', async () => {
    const api = mockApi({
      ...base,
      'GET /v1/members': page(members),
      'POST /v1/members/bulk': {
        results: [
          { id: 'm1', ok: true },
          { id: 'm2', ok: false, error: 'forbidden' },
        ],
      },
    });
    renderApp(<MembersPage />, { permissions: all });
    await screen.findByRole('link', { name: 'Grace Hopper' });
    await userEvent.click(
      screen.getByRole('checkbox', { name: 'Sélectionner tous les membres de la page' }),
    );
    const bar = screen.getByRole('form', { name: 'Actions groupées' });
    expect(within(bar).getByText('2 membres sélectionnés')).toBeInTheDocument();
    await screen.findAllByRole('option', { name: 'Bureau' });
    fireEvent.change(within(bar).getByLabelText('Statut'), { target: { value: 'bureau' } });
    await userEvent.click(within(bar).getByRole('button', { name: 'Appliquer' }));
    expect(await within(bar).findByText(/m2 : Vous n'avez pas la permission/)).toBeInTheDocument();
    expect(api.find('POST /v1/members/bulk')[0]?.body).toEqual({
      ids: ['m1', 'm2'],
      action: 'update',
      status: 'bureau',
    });
  });

  it('sets poles, sites, deletes and clears the selection on full success', async () => {
    const api = mockApi({
      ...base,
      'GET /v1/members': page(members),
      'POST /v1/members/bulk': (c: { body: { ids: string[] } }) => ({
        results: c.body.ids.map((id) => ({ id, ok: true })),
      }),
    });
    renderApp(<MembersPage />, { permissions: all });
    await screen.findByRole('link', { name: 'Grace Hopper' });
    const boxes = () => screen.getAllByRole('checkbox', { name: /^Sélectionner (Grace|Alan)/ });
    await userEvent.click(boxes()[0] as HTMLElement);
    await userEvent.click(boxes()[1] as HTMLElement);
    await userEvent.click(boxes()[1] as HTMLElement);
    const bar = () => screen.getByRole('form', { name: 'Actions groupées' });
    const action = () => within(bar()).getByLabelText('Action');

    fireEvent.change(action(), { target: { value: 'poles' } });
    await userEvent.click(within(bar()).getByRole('checkbox', { name: 'Vélo' }));
    await userEvent.click(within(bar()).getByRole('checkbox', { name: 'Tech' }));
    await userEvent.click(within(bar()).getByRole('checkbox', { name: 'Tech' }));
    await userEvent.click(within(bar()).getByRole('button', { name: 'Appliquer' }));
    await waitFor(() =>
      expect(screen.queryByRole('form', { name: 'Actions groupées' })).toBeNull(),
    );
    expect(api.find('POST /v1/members/bulk')[0]?.body).toEqual({
      ids: ['m1'],
      action: 'update',
      poles: ['velo'],
    });

    await userEvent.click(boxes()[0] as HTMLElement);
    fireEvent.change(action(), { target: { value: 'sites' } });
    await userEvent.click(await within(bar()).findByRole('checkbox', { name: 'Lyon' }));
    await userEvent.click(within(bar()).getByRole('button', { name: 'Appliquer' }));
    await waitFor(() => expect(api.find('POST /v1/members/bulk')).toHaveLength(2));
    expect(api.find('POST /v1/members/bulk')[1]?.body).toMatchObject({ site_ids: ['lyon'] });

    await userEvent.click(boxes()[0] as HTMLElement);
    fireEvent.change(action(), { target: { value: 'delete' } });
    expect(within(bar()).getByText(/suspendus/)).toBeInTheDocument();
    await userEvent.click(within(bar()).getByRole('button', { name: 'Appliquer' }));
    await waitFor(() => expect(api.find('POST /v1/members/bulk')).toHaveLength(3));
    expect(api.find('POST /v1/members/bulk')[2]?.body).toEqual({ ids: ['m1'], action: 'delete' });
  });

  it('shows only permitted choices and reports request errors', async () => {
    mockApi({
      ...base,
      'GET /v1/members': page(members),
      'POST /v1/members/bulk': () => problem(429, 'rate_limited'),
    });
    renderApp(<MembersPage />, {
      permissions: [Permissions.membersRead, Permissions.membersDelete],
    });
    await screen.findByRole('link', { name: 'Grace Hopper' });
    await userEvent.click(screen.getAllByRole('checkbox')[1] as HTMLElement);
    const options = within(screen.getByLabelText('Action')).getAllByRole('option');
    expect(options.map((o) => o.textContent)).toEqual(['Lancer le départ', 'Restaurer']);
    await userEvent.click(screen.getByRole('button', { name: 'Appliquer' }));
    expect(await screen.findByText(/Trop de requêtes/)).toBeInTheDocument();
  });

  it('hides the bulk bar without update or delete permission', async () => {
    mockApi({ ...base, 'GET /v1/members': page(members) });
    renderApp(<MembersPage />, { permissions: [Permissions.membersRead] });
    await screen.findByRole('link', { name: 'Grace Hopper' });
    await userEvent.click(screen.getAllByRole('checkbox')[1] as HTMLElement);
    expect(screen.queryByRole('form', { name: 'Actions groupées' })).not.toBeInTheDocument();
  });
});

describe('statusLabel', () => {
  it('uses the language and falls back to the key', () => {
    expect(statusLabel(statuses, 'actif', 'en')).toBe('Active');
    expect(statusLabel(statuses, 'actif', 'fr')).toBe('Actif');
    expect(statusLabel(statuses, 'zzz', 'fr')).toBe('zzz');
    expect(statusLabel(undefined, 'actif', 'fr')).toBe('actif');
  });
});
