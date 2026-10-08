import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { type AppRenderOptions, mockApi, page, problem } from '../../test/app';
import { chooseOption } from '../../test/fields';
import { member, sites, statuses } from '../../test/fixtures';
import { currentSearch, renderWithRouter } from '../../test/router';
import { MembersPage } from './MembersPage';
import { parseMembersSearch } from './overlays';
import { memberName, siteNames, statusLabel } from './queries';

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

function renderPage(url = '/app/members', options: AppRenderOptions = {}) {
  return renderWithRouter(<MembersPage />, { url, permissions: all, ...options });
}

describe('member helpers', () => {
  it('labels statuses, members and sites and parses the search', () => {
    expect(statusLabel(statuses, 'active', 'en')).toBe('Active');
    expect(statusLabel(statuses, 'active', 'fr')).toBe('Actif');
    expect(statusLabel(statuses, 'zzz', 'fr')).toBe('zzz');
    expect(statusLabel(undefined, 'active', 'fr')).toBe('active');
    expect(memberName(member({ display_name: '' }))).toBe('Grace Hopper');
    expect(siteNames(sites, ['paris', 'x'])).toBe('Paris, x');
    expect(
      parseMembersSearch({ panel: 'member', id: 'm1', tab: 'nope', modal: 'member-new' }),
    ).toEqual({
      panel: 'member',
      id: 'm1',
      tab: undefined,
      modal: 'member-new',
      member: undefined,
      sub: undefined,
    });
  });
});

describe('MembersPage', () => {
  it('lists members with statuses and pagination, read-only', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...base,
      'GET /v1/members': (c: { query: URLSearchParams }) =>
        c.query.get('cursor')
          ? page([member({ id: 'm2', display_name: '', first_name: 'Alan', last_name: 'Turing' })])
          : page([member({ deleted_at: '2026-01-01T00:00:00Z' })], 'c2'),
    });
    renderPage('/app/members', { permissions: [Permissions.membersRead] });
    const table = await screen.findByRole('grid', { name: 'Membres' });
    expect(await within(table).findByText('Grace Hopper')).toBeInTheDocument();
    expect(within(table).getByText('Départ en cours')).toBeInTheDocument();
    expect(await within(table).findByText('Actif')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Nouveau membre' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Exporter (CSV)' })).not.toBeInTheDocument();
    expect(within(table).queryAllByRole('checkbox')).toHaveLength(0);
    await user.click(screen.getByRole('button', { name: /Page suivante/ }));
    expect(await within(table).findByText('Alan Turing')).toBeInTheDocument();
    expect(api.find('GET /v1/members').at(-1)?.query.get('cursor')).toBe('c2');
  });

  it('shows the empty state and the load error with retry', async () => {
    const user = userEvent.setup();
    let fail = true;
    mockApi({ ...base, 'GET /v1/members': () => (fail ? problem(500, 'internal') : page([])) });
    renderPage();
    const retry = await screen.findByRole('button', { name: 'Réessayer' });
    fail = false;
    await user.click(retry);
    expect(await screen.findByText('Aucun membre ne correspond à ces critères.')).toBeVisible();
  });

  it('debounces the search and applies filters, then resets them', async () => {
    const user = userEvent.setup();
    const api = mockApi({ ...base, 'GET /v1/members': page([member()]) });
    renderPage();
    await screen.findByText('Grace Hopper');
    const search = screen.getByRole('searchbox');
    fireEvent.change(search, { target: { value: 'g' } });
    await new Promise((r) => setTimeout(r, 400));
    expect(api.find('GET /v1/members').some((c) => c.query.has('q'))).toBe(false);
    fireEvent.change(search, { target: { value: 'gra' } });
    await waitFor(() => expect(api.find('GET /v1/members').at(-1)?.query.get('q')).toBe('gra'));
    await chooseOption(user, 'Statut', 'Bureau');
    await chooseOption(user, 'Pôle', 'Vélo');
    await chooseOption(user, /Tous Site/, 'Lyon');
    await user.click(screen.getByRole('switch', { name: 'Inclure les départs' }));
    await waitFor(() => {
      const q = api.find('GET /v1/members').at(-1)?.query;
      expect(Object.fromEntries(q ?? [])).toEqual({
        q: 'gra',
        status: 'board',
        pole: 'bike',
        site: 'lyon',
        include_deleted: 'true',
        limit: '25',
      });
    });
    await user.click(screen.getByRole('button', { name: 'Réinitialiser les filtres' }));
    await waitFor(() =>
      expect(Object.fromEntries(api.find('GET /v1/members').at(-1)?.query ?? [])).toEqual({
        include_deleted: 'true',
        limit: '25',
      }),
    );
  });

  it('exports the filtered list as CSV and reports export errors', async () => {
    const user = userEvent.setup();
    vi.stubGlobal(
      'URL',
      Object.assign(URL, { createObjectURL: vi.fn(() => 'blob:x'), revokeObjectURL: vi.fn() }),
    );
    const click = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {});
    let fail = false;
    const api = mockApi({
      ...base,
      'GET /v1/members': page([member()]),
      'GET /v1/members/export.csv': () =>
        fail ? problem(403, 'step_up_required') : new Response('id\n'),
    });
    renderPage();
    await user.click(await screen.findByRole('button', { name: 'Exporter (CSV)' }));
    await waitFor(() => expect(click).toHaveBeenCalled());
    expect(api.find('GET /v1/members/export.csv')).toHaveLength(1);
    fail = true;
    await user.click(screen.getByRole('button', { name: 'Exporter (CSV)' }));
    expect(
      await screen.findByRole('link', { name: "Valider avec une clé d'accès" }),
    ).toBeInTheDocument();
  });

  it('opens the slide-out from a row and the edit modal from the row menu', async () => {
    const user = userEvent.setup();
    mockApi({ ...base, 'GET /v1/members': page([member()]), 'GET /v1/members/m1': member() });
    const { router } = renderPage();
    await user.click(await screen.findByText('Grace Hopper'));
    expect(await screen.findByRole('dialog', { name: 'Grace Hopper' })).toBeInTheDocument();
    expect(currentSearch(router)).toBe('?panel=member&id=m1');
    await user.click(screen.getByRole('tab', { name: 'Historique' }));
    await waitFor(() => expect(currentSearch(router)).toContain('tab=history'));
    await user.keyboard('{Escape}');
    await waitFor(() => expect(currentSearch(router)).toBe(''));
    await user.click(await screen.findByRole('button', { name: 'Actions' }));
    await user.click(await screen.findByRole('menuitem', { name: 'Modifier' }));
    expect(await screen.findByRole('dialog', { name: 'Modifier le profil' })).toBeInTheDocument();
    expect(currentSearch(router)).toBe('?modal=member-edit&member=m1');
  });
});

describe('bulk actions', () => {
  const members = [member(), member({ id: 'm2', display_name: 'Alan Turing' })];

  async function selectAll(user: ReturnType<typeof userEvent.setup>) {
    await screen.findByText('Alan Turing');
    await user.click(screen.getAllByRole('checkbox')[0] as HTMLElement);
    return screen.getByRole('region', { name: '2 éléments sélectionnés' });
  }

  it('changes the status in a modal and lists failures', async () => {
    const user = userEvent.setup();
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
    renderPage();
    const bar = await selectAll(user);
    await user.click(within(bar).getByRole('button', { name: 'Changer le statut' }));
    const dialog = await screen.findByRole('dialog', { name: 'Changer le statut' });
    await user.click(within(dialog).getByRole('button', { name: 'Appliquer' }));
    expect(within(dialog).getByText('Ce champ est obligatoire.')).toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', { name: /Statut/ }));
    await user.click(await screen.findByRole('option', { name: 'Bureau' }));
    await user.click(within(dialog).getByRole('button', { name: 'Appliquer' }));
    expect(await screen.findByText(/n'a pas pu être modifié/)).toBeInTheDocument();
    expect(api.find('POST /v1/members/bulk')[0]?.body).toEqual({
      ids: ['m1', 'm2'],
      action: 'update',
      status: 'board',
    });
    expect(screen.getByRole('region', { name: '1 élément sélectionné' })).toBeInTheDocument();
  });

  it('sets poles and sites, departs and restores after confirmation', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...base,
      'GET /v1/members': page(members),
      'POST /v1/members/bulk': (c: { body: { ids: string[] } }) => ({
        results: c.body.ids.map((id) => ({ id, ok: true })),
      }),
    });
    renderPage();
    let bar = await selectAll(user);
    await user.click(within(bar).getByRole('button', { name: 'Définir les pôles' }));
    let dialog = await screen.findByRole('dialog', { name: 'Définir les pôles' });
    await user.click(within(dialog).getByRole('checkbox', { name: 'Vélo' }));
    await user.click(within(dialog).getByRole('button', { name: 'Appliquer' }));
    await waitFor(() => expect(api.find('POST /v1/members/bulk')).toHaveLength(1));
    expect(api.find('POST /v1/members/bulk')[0]?.body).toMatchObject({ poles: ['bike'] });

    bar = await selectAll(user);
    await user.click(within(bar).getByRole('button', { name: 'Définir les sites' }));
    dialog = await screen.findByRole('dialog', { name: 'Définir les sites' });
    await user.click(within(dialog).getByRole('checkbox', { name: 'Lyon' }));
    await user.click(within(dialog).getByRole('button', { name: 'Appliquer' }));
    await waitFor(() => expect(api.find('POST /v1/members/bulk')).toHaveLength(2));
    expect(api.find('POST /v1/members/bulk')[1]?.body).toMatchObject({ site_ids: ['lyon'] });

    bar = await selectAll(user);
    await user.click(within(bar).getByRole('button', { name: 'Lancer le départ' }));
    const confirm = await screen.findByRole('dialog', { name: 'Lancer le départ' });
    expect(within(confirm).getByText(/suspendus/)).toBeInTheDocument();
    await user.click(within(confirm).getByRole('button', { name: 'Lancer le départ' }));
    await waitFor(() => expect(api.find('POST /v1/members/bulk')).toHaveLength(3));
    expect(api.find('POST /v1/members/bulk')[2]?.body).toEqual({
      ids: ['m1', 'm2'],
      action: 'delete',
    });

    bar = await selectAll(user);
    await user.click(within(bar).getByRole('button', { name: 'Restaurer' }));
    await user.click(
      within(await screen.findByRole('dialog', { name: 'Restaurer' })).getByRole('button', {
        name: 'Restaurer',
      }),
    );
    await waitFor(() => expect(api.find('POST /v1/members/bulk')).toHaveLength(4));
  });

  it('shows only permitted actions and reports request errors', async () => {
    const user = userEvent.setup();
    mockApi({
      ...base,
      'GET /v1/members': page(members),
      'POST /v1/members/bulk': () => problem(429, 'rate_limited'),
    });
    renderPage('/app/members', {
      permissions: [Permissions.membersRead, Permissions.membersDelete],
    });
    const bar = await selectAll(user);
    expect(within(bar).queryByRole('button', { name: 'Changer le statut' })).toBeNull();
    await user.click(within(bar).getByRole('button', { name: 'Restaurer' }));
    await user.click(
      within(await screen.findByRole('dialog', { name: 'Restaurer' })).getByRole('button', {
        name: 'Restaurer',
      }),
    );
    expect(await screen.findByText(/Trop de requêtes/)).toBeInTheDocument();
  });
});
