import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { ProjectProduction } from '../../../api/projectProductionTypes';
import { Permissions } from '../../../lib/permissions';
import { type ApiCall, mockApi, page, problem } from '../../../test/app';
import {
  lineCounts,
  option,
  optionLine,
  production,
  productionLine,
  unit,
} from '../../../test/productionFixtures';
import { PROJECT_ID, project } from '../../../test/projectFixtures';
import { currentSearch, renderWithRouter } from '../../../test/router';
import { ProjectPanel } from '../ProjectPanel';

const P = `/v1/projects/${PROJECT_ID}`;
const PRODUCTION = `${P}/production`;
const STATUS = `POST ${PRODUCTION}/status`;
const ONE = 'PATCH /v1/projects/items/U1';
const PERMS = [Permissions.projectItemRead, Permissions.salesOrderRead];

const units = [
  unit({ options: [option()] }),
  unit({ id: 'U2', index: 2, code: 'P-AAAA0002', status: 'done' }),
];

function setup(data: Partial<ProjectProduction> = {}, routes: Record<string, unknown> = {}) {
  const api = mockApi({
    [`GET ${P}`]: project({ order_id: 'O1', modules: ['production'] }),
    [`GET ${PRODUCTION}`]: production(data),
    [`GET ${PRODUCTION}/tasks`]: page([]),
    [`GET ${PRODUCTION}/items`]: (c: ApiCall) =>
      page(c.query.get('line') === 'L1' || c.query.has('status') ? units : []),
    [STATUS]: { changed: 1 },
    [ONE]: units[0],
    'GET /v1/projects/items/U1': units[0],
    ...routes,
  });
  const view = renderWithRouter(<ProjectPanel />, {
    url: `/app/projects?panel=project&id=${PROJECT_ID}&tab=production`,
    permissions: PERMS,
  });
  return { api, user: userEvent.setup(), ...view };
}

const tree = () => screen.findByRole('treegrid', { name: 'Articles vendus' });
const row = async (name: RegExp) => within(await tree()).findByRole('row', { name });

describe('production dashboard', () => {
  it('shows where the order stands', async () => {
    setup({
      late: true,
      blocked: 2,
      workload: [
        { assignee: 'kc-1', todo: 3, in_progress: 1 },
        { todo: 4, in_progress: 0 },
      ],
      activity: [
        {
          id: 'E1',
          actor: 'kc-1',
          action: 'status',
          detail: { status: 'done' },
          at: '2026-12-01T10:00:00Z',
        },
      ],
    });
    expect(await screen.findByText('25 %')).toBeInTheDocument();
    expect(screen.getByText('Pièces : 10/20')).toBeInTheDocument();
    expect(screen.getByText('Options : 0/20')).toBeInTheDocument();
    expect(screen.getByText('Pièces complètes : 0/20')).toBeInTheDocument();
    expect(screen.getByText('En retard')).toBeInTheDocument();
    expect(screen.getByText('2 échecs sans remplacement')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Commande C-PARIS-2026-0001' })).toHaveAttribute(
      'href',
      '/app/sales/orders?panel=order&id=O1',
    );
    expect(screen.getByText('3 à faire, 1 en cours')).toBeInTheDocument();
    expect(screen.getByText('Non attribuées')).toBeInTheDocument();
    expect(screen.getByText('Statut : Terminé')).toBeInTheDocument();
  });

  it('explains why everything made is not finished', async () => {
    const done = { ...production().progress, done: 40, percent: 100 };
    const { unmount } = setup({ progress: done, blocked: 1, open_tasks: 2 });
    expect(await screen.findByText('1 échec sans remplacement')).toBeInTheDocument();
    expect(screen.getByText("2 tâches de la commande ou d'un lot à finir")).toBeInTheDocument();
    expect(screen.getByText(/il reste ces points/)).toBeInTheDocument();
    unmount();
    // A server that does not count them yet.
    setup({ progress: done, blocked: undefined });
    expect(await screen.findByText('100 %')).toBeInTheDocument();
    expect(screen.queryByText(/sans remplacement|à finir|il reste/)).toBeNull();
  });

  it('reads the units of a line when it opens, with their options', async () => {
    const { api, user } = setup({
      lines: [productionLine(), optionLine(), productionLine({ line_id: 'L3', name: 'Badge' })],
    });
    await user.click(await row(/^Mug$/));
    expect(await row(/Mug 1\/20/)).toBeInTheDocument();
    const reads = api.find(`GET ${PRODUCTION}/items`).filter((c) => c.query.has('line'));
    expect(reads).toHaveLength(1);
    expect(reads[0]?.query.get('limit')).toBe('25');
    expect(within(await tree()).queryByText(/Bon café/)).toBeNull();
    await user.click(await row(/Mug 1\/20/));
    expect(await screen.findByRole('dialog', { name: 'Mug 1/20' })).toBeInTheDocument();
  });

  it('loads the next page on request', async () => {
    const { api, user } = setup(
      { lines: [productionLine()], progress: { ...production().progress, items: 20 } },
      {
        [`GET ${PRODUCTION}/items`]: (c: ApiCall) => {
          if (!c.query.has('line')) return page([]);
          return c.query.has('cursor')
            ? page([unit({ id: 'U9', index: 9, code: 'P-AAAA0009' })])
            : page(units, 'next');
        },
      },
    );
    await user.click(await screen.findByRole('button', { name: 'Afficher la suite' }));
    expect(await row(/Mug 9\/20/)).toBeInTheDocument();
    expect(api.find(`GET ${PRODUCTION}/items`).at(-1)?.query.get('cursor')).toBe('next');
  });

  it('marks what the order no longer asks for', async () => {
    const items = page([unit({ surplus: true }), unit({ id: 'U2', index: 2 })]);
    setup({}, { [`GET ${PRODUCTION}/items`]: items });
    const mark = 'Plus demandé par la commande';
    expect(within(await row(/Mug 1\/20/)).getByText(mark)).toBeInTheDocument();
    expect(within(await row(/Mug 2\/20/)).queryByText(mark)).toBeNull();
  });

  it('finishes an item with one press', async () => {
    const { api, user } = setup();
    await user.click(await screen.findByRole('button', { name: 'Terminer : Mug 1/20' }));
    await waitFor(() => expect(api.find(ONE)).toHaveLength(1));
    expect(api.find(ONE)[0]?.body).toEqual({
      status: 'done',
      include_options: false,
    });
  });

  it('sets what an item waits for from its menu, or with a note', async () => {
    const { api, user, router } = setup();
    const open = async () =>
      user.click(await screen.findByRole('button', { name: /Mug 1\/20 : À faire/ }));
    await open();
    await user.click(await screen.findByRole('menuitem', { name: 'Attend une livraison' }));
    await waitFor(() =>
      expect(api.find(ONE)[0]?.body).toMatchObject({
        status: 'waiting',
        waiting_reason: 'delivery',
      }),
    );
    await waitFor(open);
    await user.click(await screen.findByRole('menuitem', { name: 'En attente, avec une note…' }));
    expect(currentSearch(router)).toContain('dialog=production-status');
    const dialog = await screen.findByRole('dialog', { name: 'Changer le statut' });
    await user.type(within(dialog).getByRole('textbox', { name: 'Note' }), 'Lundi');
    await user.click(within(dialog).getByRole('button', { name: 'Appliquer' }));
    await waitFor(() =>
      expect(api.find(ONE)[1]?.body).toMatchObject({
        status: 'waiting',
        waiting_note: 'Lundi',
      }),
    );
  });

  it('changes a whole line, with its options', async () => {
    const { api, user } = setup();
    const line = await row(/^Mug$/);
    await user.click(
      within(line)
        .getAllByRole('button', { name: /Actions/ })
        .at(-1) as Element,
    );
    await user.click(await screen.findByRole('menuitem', { name: 'Changer toute la ligne' }));
    const dialog = await screen.findByRole('dialog', { name: 'Changer le statut' });
    await user.click(within(dialog).getByRole('checkbox', { name: /Avec leurs options/ }));
    await user.click(within(dialog).getByRole('button', { name: 'Appliquer' }));
    await waitFor(() =>
      expect(api.find(STATUS)[0]?.body).toEqual({
        line_id: 'L1',
        status: 'done',
        include_options: true,
      }),
    );
  });

  it('changes and groups the selection', async () => {
    const { api, user } = setup({}, { [`POST ${PRODUCTION}/groups`]: unit({ kind: 'group' }) });
    const pick = async (name: RegExp) => user.click(await screen.findByRole('checkbox', { name }));
    await pick(/Sélectionner Mug 1\/20/);
    await pick(/Sélectionner Mug 2\/20/);
    const bar = await screen.findByRole('region', { name: '2 sélectionnés' });
    await user.click(within(bar).getByRole('checkbox', { name: 'Avec leurs options' }));
    await user.click(within(bar).getByRole('button', { name: 'Démarrer' }));
    await waitFor(() =>
      expect(api.find(STATUS)[0]?.body).toEqual({
        item_ids: ['U1', 'U2'],
        status: 'in_progress',
        include_options: true,
      }),
    );
    await waitFor(() => expect(screen.queryByRole('region', { name: /sélectionnés/ })).toBeNull());

    await pick(/Sélectionner Mug 1\/20/);
    await pick(/Sélectionner Mug 2\/20/);
    await user.click(screen.getByRole('button', { name: 'Autres actions sur la sélection' }));
    await user.click(await screen.findByRole('menuitem', { name: 'Regrouper dans un lot' }));
    const dialog = await screen.findByRole('dialog', { name: 'Regrouper dans un lot' });
    await user.type(within(dialog).getByRole('textbox'), 'Carton 1');
    await user.click(within(dialog).getByRole('button', { name: 'Regrouper dans un lot' }));
    await waitFor(() =>
      expect(api.find(`POST ${PRODUCTION}/groups`)[0]?.body).toEqual({
        name: 'Carton 1',
        item_ids: ['U1', 'U2'],
      }),
    );
  });

  it('filters by status and searches codes', async () => {
    const { api, user } = setup();
    await user.click(await screen.findByRole('button', { name: /En attente\s*1/ }));
    await waitFor(() =>
      expect(api.find(`GET ${PRODUCTION}/items`).at(-1)?.query.get('status')).toBe('waiting'),
    );
    expect(await screen.findByText('Résultats')).toBeInTheDocument();
    await user.type(screen.getByRole('searchbox', { name: 'Rechercher une pièce' }), 'P-AAAA0001');
    await waitFor(() =>
      expect(api.find(`GET ${PRODUCTION}/items`).at(-1)?.query.get('q')).toBe('P-AAAA0001'),
    );
  });

  it('shows the items the order dropped apart', async () => {
    const { api, user } = setup({ lines: [productionLine({ counts: lineCounts({ total: 1 }) })] });
    await user.click(await row(/Conservés, hors de la commande/));
    await waitFor(() =>
      expect(api.find(`GET ${PRODUCTION}/items`).some((c) => c.query.get('roots') === 'true')).toBe(
        true,
      ),
    );
  });

  it('goes through the dropped items one page at a time', async () => {
    const pages: Record<string, unknown> = {
      '': page([unit({ id: 'U1' })], 'c1'),
      c1: page([unit({ id: 'X1', line_id: 'GONE', name: 'Ancien', count: 1 })], 'c2'),
      c2: page([unit({ id: 'X2', line_id: 'GONE', name: 'Dernier', count: 1 })]),
    };
    const { api, user } = setup(
      {
        lines: [
          productionLine({ counts: lineCounts({ total: 1 }) }),
          productionLine({ line_id: 'L3', counts: lineCounts() }),
        ],
      },
      {
        [`GET ${PRODUCTION}/items`]: (c: ApiCall) =>
          c.query.has('roots') ? pages[c.query.get('cursor') ?? ''] : page([]),
      },
    );
    const reads = () => api.find(`GET ${PRODUCTION}/items`).filter((c) => c.query.has('roots'));
    await user.click(await row(/Conservés, hors de la commande/));
    expect(await screen.findByText('Aucune parmi la première pièce lue.')).toBeInTheDocument();
    expect(reads()).toHaveLength(1);
    await user.click(screen.getByRole('button', { name: 'Afficher la suite' }));
    expect(await row(/Ancien/)).toBeInTheDocument();
    expect(reads()).toHaveLength(2);
    expect(screen.queryByText(/Aucune parmi/)).toBeNull();
    await user.click(screen.getByRole('button', { name: 'Afficher la suite' }));
    expect(await row(/Dernier/)).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Afficher la suite' })).toBeNull();
  });
});

describe('production banner', () => {
  it('updates from the order and tells what was done', async () => {
    const { api, user } = setup(
      { outdated: true },
      {
        [`POST ${PRODUCTION}/sync`]: { created: 2, tasks: 0, cancelled: 1, updated: 0, kept: 3 },
      },
    );
    await user.click(
      await screen.findByRole('button', { name: 'Mettre à jour depuis la commande' }),
    );
    expect(await screen.findByText('2 éléments créés')).toBeInTheDocument();
    expect(screen.getByText('1 élément annulé')).toBeInTheDocument();
    expect(screen.getByText('3 éléments conservés, car déjà commencés')).toBeInTheDocument();
    expect(screen.queryByText(/éléments? modifié/)).toBeNull();
    expect(api.find(`GET ${PRODUCTION}`).length).toBeGreaterThan(1);
  });

  it('does not offer the update without the rights', async () => {
    setup({ outdated: true, capabilities: { update_task: true } });
    expect(await screen.findByText('La commande a changé')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: /Mettre à jour/ })).toBeNull();
    expect(screen.queryByRole('button', { name: 'Fichiers de production' })).toBeNull();
  });

  it('explains a closed order and lets nothing change', async () => {
    setup({ locked: true, outdated: true });
    expect(await screen.findByText('Commande close')).toBeInTheDocument();
    expect(await row(/Mug 1\/20/)).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: /Terminer : / })).toBeNull();
    expect(screen.queryByRole('button', { name: /Mettre à jour/ })).toBeNull();
  });

  it('stays calm while the old items are being copied', async () => {
    const { user } = setup({}, { [ONE]: () => problem(503, 'production_importing') });
    await user.click(await screen.findByRole('button', { name: 'Terminer : Mug 1/20' }));
    expect(await screen.findByText('Reprise des anciennes pièces en cours')).toBeInTheDocument();
  });

  it('says when the production cannot be read, or has no order', async () => {
    const { unmount } = setup({}, { [`GET ${PRODUCTION}`]: () => problem(403, 'forbidden') });
    expect(await screen.findByText(/ne pouvez pas consulter la production/)).toBeInTheDocument();
    unmount();
    setup({ order: undefined, lines: [], progress: { ...production().progress, items: 0 } });
    expect(await screen.findByText('Aucune commande liée')).toBeInTheDocument();
  });
});
