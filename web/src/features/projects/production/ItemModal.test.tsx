import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it } from 'vitest';
import type { ProductionItem } from '../../../api/projectProductionTypes';
import { Permissions } from '../../../lib/permissions';
import { mockApi, noContent, page, problem } from '../../../test/app';
import { option, production, unit } from '../../../test/productionFixtures';
import { PROJECT_ID, project } from '../../../test/projectFixtures';
import { currentSearch, renderWithRouter } from '../../../test/router';
import { productionTask } from '../../../test/salesFixtures';
import { ProjectPanel } from '../ProjectPanel';

const P = `/v1/projects/${PROJECT_ID}`;
const J = '/v1/projects/items/U1';
const svg = () =>
  new Response('<svg width="62mm" height="100mm"/>', {
    headers: { 'Content-Type': 'image/svg+xml' },
  });

function setup(
  item: Partial<ProductionItem> = {},
  routes: Record<string, unknown> = {},
  permissions: string[] = [],
) {
  const api = mockApi({
    [`GET ${P}`]: project({ order_id: 'O1', modules: ['production'] }),
    [`GET ${P}/production`]: production(),
    [`GET ${P}/production/tasks`]: page([]),
    [`GET ${P}/production/items`]: page([]),
    [`GET ${J}`]: unit(item),
    ...routes,
  });
  const view = renderWithRouter(<ProjectPanel />, {
    url: `/app/projects?panel=project&id=${PROJECT_ID}&tab=production&modal=production-item&item=U1`,
    permissions: [Permissions.projectItemRead, ...permissions],
  });
  return { api, user: userEvent.setup(), ...view };
}

beforeEach(() => {
  URL.createObjectURL = () => 'blob:label';
  URL.revokeObjectURL = () => {};
});

const itemWindow = () => screen.findByRole('dialog', { name: 'Mug 1/20' });

describe('item window', () => {
  it('shows what to apply and the options as a tree', async () => {
    const pictures = Array.from({ length: 8 }, (_, i) => ({
      id: `F${i}`,
      name: `photo-${i}.png`,
      content_type: 'image/png',
    }));
    const { user, router } = setup(
      {
        options: [
          option({
            options: [option({ id: 'V2', name: 'Dorure', code: 'P-BBBB0002' })],
            personalization: [
              { key: 'quote', label: 'Citation', type: 'text', text: 'Bon café' },
              { key: 'logo', label: 'Logo', type: 'image', files: pictures },
              {
                key: 'plan',
                label: 'Plan',
                type: 'file',
                files: [{ id: 'F9', name: 'plan.stl', content_type: 'model/stl' }],
              },
            ],
          }),
        ],
      },
      { 'GET /v1/projects/items/V2': option({ id: 'V2', name: 'Dorure', count: 1 }) },
    );
    const panel = await itemWindow();
    const apply = await within(panel).findByRole('region', { name: 'À appliquer' });
    expect(within(apply).getAllByText('Bon café')).toHaveLength(2);
    expect(within(apply).getByRole('button', { name: 'plan.stl' })).toBeInTheDocument();
    // Pictures come a few at a time.
    expect(within(apply).getByText('photo-5.png')).toBeInTheDocument();
    expect(within(apply).queryByText('photo-6.png')).toBeNull();
    await user.click(within(apply).getByRole('button', { name: 'Voir les 8 images' }));
    expect(within(apply).getByText('photo-7.png')).toBeInTheDocument();
    const tree = within(panel).getByRole('treegrid', { name: 'Options' });
    await user.click(within(tree).getByRole('row', { name: /Dorure/ }));
    await waitFor(() => expect(currentSearch(router)).toContain('item=V2'));
  });

  it('adds tasks and notes, and moves the tasks forward', async () => {
    const { api, user } = setup(
      { tasks: [productionTask({ name: 'Poncer', text: 'Grain 120' })] },
      {
        'POST /v1/projects/tasks/T1/status': { items: [] },
        'PATCH /v1/projects/tasks/T1': productionTask(),
        [`POST ${J}/tasks`]: productionTask(),
        [`PATCH ${J}`]: unit(),
      },
    );
    const panel = await itemWindow();
    expect(await within(panel).findByText('Grain 120')).toBeInTheDocument();
    await user.click(within(panel).getByRole('button', { name: 'Terminer' }));
    await waitFor(() =>
      expect(api.find('POST /v1/projects/tasks/T1/status')[0]?.body).toEqual({
        status: 'done',
        cascade: false,
      }),
    );
    await waitFor(() =>
      expect(within(panel).getByRole('button', { name: "Je m'en charge" })).toBeEnabled(),
    );
    await user.click(within(panel).getByRole('button', { name: "Je m'en charge" }));
    await waitFor(() =>
      expect(api.find('PATCH /v1/projects/tasks/T1')[0]?.body).toEqual({ assignee_id: 'kc-1' }),
    );
    await user.click(within(panel).getByRole('button', { name: 'Ajouter une tâche' }));
    await user.click(within(panel).getByRole('button', { name: 'Ajouter' }));
    expect(await within(panel).findByText('Ce champ est obligatoire.')).toBeInTheDocument();
    await user.type(within(panel).getByRole('textbox', { name: 'Tâche' }), 'Vernir');
    await user.click(within(panel).getByRole('button', { name: 'Ajouter' }));
    await waitFor(() =>
      expect(api.find(`POST ${J}/tasks`)[0]?.body).toMatchObject({ name: 'Vernir' }),
    );
    await user.click(within(panel).getByRole('button', { name: 'Ajouter une note' }));
    await user.type(within(panel).getByRole('textbox', { name: 'Notes' }), 'Fragile');
    await user.click(within(panel).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find(`PATCH ${J}`)[0]?.body).toEqual({ notes: 'Fragile' }));
  });

  it('reads the history and draws the label when unfolded', async () => {
    const { api, user } = setup(
      {},
      {
        [`GET ${J}/history`]: {
          items: [{ id: 'E1', actor: 'kc-1', action: 'created', at: '2026-12-01T10:00:00Z' }],
        },
        [`GET ${J}/label.svg`]: svg,
      },
    );
    const panel = await itemWindow();
    await user.click(await within(panel).findByText('Historique'));
    expect(api.find(`GET ${J}/label.svg`)).toHaveLength(0);
    expect(await within(panel).findByText('Création')).toBeInTheDocument();
    await user.click(within(panel).getByText('Étiquette'));
    expect(await within(panel).findByRole('img', { name: /Étiquette de Mug/ })).toBeInTheDocument();
  });

  it('reports a failure and goes on with the item to make again', async () => {
    const { api, user, router } = setup(
      { options: [option()] },
      {
        [`POST ${J}/failure`]: {
          item: unit({ status: 'failed' }),
          replacement: unit({ id: 'U7', code: 'P-NEW00001' }),
          need_id: 'N1',
        },
        'GET /v1/projects/items/U7': unit({ id: 'U7' }),
        'POST /v1/sales/orders/O1/purchases': { id: 'L1' },
      },
      [Permissions.salesOrderUpdate],
    );
    const panel = await itemWindow();
    await user.click(await within(panel).findByRole('button', { name: 'Signaler un échec' }));
    const dialog = await screen.findByRole('dialog', { name: 'Échec : Mug 1/20' });
    await user.click(within(dialog).getByRole('button', { name: 'Signaler' }));
    expect(api.find(`POST ${J}/failure`)).toHaveLength(0);
    expect(within(dialog).getByText('Son option est à refaire aussi.')).toBeInTheDocument();
    await user.type(within(dialog).getByRole('textbox'), 'Fêlé');
    await user.click(within(dialog).getByRole('checkbox', { name: /Racheter la matière/ }));
    await user.click(within(dialog).getByRole('button', { name: 'Signaler' }));
    await waitFor(() =>
      expect(api.find(`POST ${J}/failure`)[0]?.body).toEqual({
        reason: 'Fêlé',
        replace: true,
        rebuy: true,
      }),
    );
    await waitFor(() =>
      expect(api.find('POST /v1/sales/orders/O1/purchases')[0]?.body).toMatchObject({
        kind: 'need',
        ref_id: 'N1',
        item_id: 'U7',
      }),
    );
    await waitFor(() => expect(currentSearch(router)).toContain('item=U7'));
    expect(currentSearch(router)).not.toContain('dialog=');
  });

  it('never makes again what the order no longer asks for', async () => {
    const { api, user } = setup(
      { surplus: true, options: [option()] },
      { [`POST ${J}/failure`]: { item: unit({ status: 'failed', surplus: true }) } },
    );
    const panel = await itemWindow();
    expect(await within(panel).findByText('Plus demandé par la commande')).toBeInTheDocument();
    expect(within(panel).getByText(/n'atteint pas 100 %/)).toBeInTheDocument();
    await user.click(within(panel).getByRole('button', { name: 'Signaler un échec' }));
    const dialog = await screen.findByRole('dialog', { name: 'Échec : Mug 1/20' });
    expect(within(dialog).getByText(/il ne sera pas refait/)).toBeInTheDocument();
    expect(within(dialog).queryByRole('checkbox')).toBeNull();
    await user.type(within(dialog).getByRole('textbox'), 'Fêlé');
    await user.click(within(dialog).getByRole('button', { name: 'Signaler' }));
    await waitFor(() =>
      expect(api.find(`POST ${J}/failure`)[0]?.body).toEqual({
        reason: 'Fêlé',
        replace: false,
        rebuy: false,
      }),
    );
  });

  it('says a finished surplus item holds nothing back', async () => {
    setup({ surplus: true, status: 'done' });
    const panel = await itemWindow();
    expect(await within(panel).findByText(/le travail avait commencé\.$/)).toBeInTheDocument();
    expect(within(panel).queryByText(/100 %/)).toBeNull();
  });

  it('offers nothing to change without the rights', async () => {
    setup({ capabilities: {}, notes: 'Lire', tasks: [productionTask()] });
    const panel = await itemWindow();
    expect(await within(panel).findByText('Lire')).toBeInTheDocument();
    for (const name of ['Signaler un échec', 'Ajouter une tâche', 'Modifier', 'Terminer']) {
      expect(within(panel).queryByRole('button', { name })).toBeNull();
    }
  });

  it('disbands a batch', async () => {
    const { api, user, router } = setup(
      { kind: 'group', index: 1, children: [unit({ id: 'U2', index: 2 })] },
      { [`POST ${J}/ungroup`]: noContent() },
    );
    const panel = await itemWindow();
    expect(await within(panel).findByRole('row', { name: /Mug 2\/20/ })).toBeInTheDocument();
    await user.click(within(panel).getByRole('button', { name: 'Dissoudre le lot' }));
    await waitFor(() => expect(api.find(`POST ${J}/ungroup`)).toHaveLength(1));
    await waitFor(() => expect(currentSearch(router)).not.toContain('modal='));
  });

  describe('of a project the caller may not read', () => {
    const denied = () => problem(404, 'project_not_found');
    const refused = {
      [`GET ${P}`]: denied,
      [`GET ${P}/production`]: denied,
      [`GET ${P}/production/tasks`]: denied,
      [`GET ${P}/production/items`]: denied,
      [`GET ${J}/label.svg`]: svg,
      'GET /v1/devices': page([{ id: 'D1', name: 'Brother' }]),
    };

    it('reports a failure, without what needs the project', async () => {
      const { api, user } = setup(
        {},
        { ...refused, [`POST ${J}/failure`]: { item: unit({ status: 'failed' }) } },
      );
      const panel = await itemWindow();
      await user.click(await within(panel).findByRole('button', { name: 'Signaler un échec' }));
      const dialog = await screen.findByRole('dialog', { name: 'Échec : Mug 1/20' });
      expect(within(dialog).queryByRole('checkbox', { name: /Racheter/ })).toBeNull();
      await user.type(within(dialog).getByRole('textbox'), 'Fêlé');
      await user.click(within(dialog).getByRole('button', { name: 'Signaler' }));
      await waitFor(() =>
        expect(api.find(`POST ${J}/failure`)[0]?.body).toMatchObject({
          reason: 'Fêlé',
          rebuy: false,
        }),
      );
    });

    it('prints the label from the browser only', async () => {
      const { user } = setup({}, refused, [Permissions.devicesRead]);
      const panel = await itemWindow();
      await user.click(await within(panel).findByRole('button', { name: "Imprimer l'étiquette" }));
      const dialog = await screen.findByRole('dialog', { name: 'Imprimer des étiquettes' });
      expect(await within(dialog).findByRole('img', { name: /Mug 1\/20/ })).toBeInTheDocument();
      expect(within(dialog).getByRole('button', { name: /ici$/ })).toBeInTheDocument();
      // The label printers are asked through the project.
      expect(within(dialog).queryByRole('button', { name: /Envoyer/ })).toBeNull();
    });

    it('leaves the project too when closed', async () => {
      const { user, router } = setup({}, refused);
      const panel = await itemWindow();
      await user.click(await within(panel).findByRole('button', { name: 'Fermer' }));
      await waitFor(() => expect(currentSearch(router)).toBe(''));
      expect(screen.queryByRole('dialog')).toBeNull();
    });

    it('changes the status, at once or with a note', async () => {
      const { api, user } = setup({}, { ...refused, [`PATCH ${J}`]: unit() });
      const panel = await itemWindow();
      await user.click(await within(panel).findByRole('button', { name: 'Terminer : Mug 1/20' }));
      await waitFor(() =>
        expect(api.find(`PATCH ${J}`)[0]?.body).toEqual({ status: 'done', include_options: false }),
      );
      await user.click(await within(panel).findByRole('button', { name: /Mug 1\/20 : À faire/ }));
      await user.click(await screen.findByRole('menuitem', { name: 'En attente, avec une note…' }));
      const dialog = await screen.findByRole('dialog', { name: 'Changer le statut' });
      await user.type(within(dialog).getByRole('textbox', { name: 'Note' }), 'Lundi');
      await user.click(within(dialog).getByRole('button', { name: 'Appliquer' }));
      await waitFor(() =>
        expect(api.find(`PATCH ${J}`)[1]?.body).toMatchObject({
          status: 'waiting',
          waiting_note: 'Lundi',
        }),
      );
    });
  });
});
