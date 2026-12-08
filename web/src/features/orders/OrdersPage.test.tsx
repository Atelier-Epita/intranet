import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, page, problem } from '../../test/app';
import { article, counts, task } from '../../test/orderFixtures';
import { PROJECT_ID, project } from '../../test/projectFixtures';
import { renderWithRouter } from '../../test/router';
import { OrdersPage } from './OrdersPage';
import { parseOrdersSearch } from './overlays';
import { duration } from './shared';

afterEach(() => {
  vi.unstubAllGlobals();
});

const P = `/v1/projects/${PROJECT_ID}`;
const group = {
  project_id: PROJECT_ID,
  article_id: 'A1',
  operation_id: 'O2',
  project_name: 'Sweats BDE',
  article: 'Pull',
  color: 'Noir',
  operation: article.operations[1],
  ...counts(),
};

const order = {
  name: 'Sweats BDE',
  status: 'in_progress',
  articles: [article],
  operations: [],
  total: counts(),
  items: {},
  capabilities: { manage: true, produce: true },
};

const render = (url: string) =>
  renderWithRouter(<OrdersPage />, { url, permissions: [Permissions.projectsCreate] });

describe('orders helpers', () => {
  it('keeps the known search parameters and formats durations', () => {
    expect(parseOrdersSearch({ view: 'orders', id: '', nope: 'x' })).toEqual({ view: 'orders' });
    const t = ((key: string) => key) as never;
    expect([duration(5, t), duration(60, t), duration(80, t)]).toEqual([
      'orders.minutes',
      'orders.hours',
      'orders.hoursMinutes',
    ]);
  });
});

describe('OrdersPage', () => {
  it('lists what there is to do, then the orders', async () => {
    const user = userEvent.setup();
    mockApi({
      'GET /v1/projects/orders/todo': page([group]),
      'GET /v1/projects/orders': page([
        { project_id: PROJECT_ID, name: 'Sweats BDE', status: 'in_progress', ...counts() },
      ]),
    });
    render('/app/orders');
    expect(await screen.findByText('Quote')).toBeInTheDocument();
    expect(screen.getByText('1 fichier à préparer')).toBeInTheDocument();
    await user.click(screen.getByRole('tab', { name: 'Commandes' }));
    expect(await screen.findByText('Sweats BDE')).toBeInTheDocument();
    expect(screen.getByText(/1 sur 4 faits/)).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Nouvelle commande' }));
    expect(await screen.findByRole('button', { name: 'Créer la commande' })).toBeInTheDocument();
  });

  it('says when there is nothing to do, and reports a failing list', async () => {
    const user = userEvent.setup();
    mockApi({
      'GET /v1/projects/orders/todo': page([]),
      'GET /v1/projects/orders': () => problem(503, 'service_unavailable'),
    });
    render('/app/orders');
    expect(await screen.findByText('Rien à faire pour le moment')).toBeInTheDocument();
    await user.click(screen.getByRole('tab', { name: 'Commandes' }));
    expect(await screen.findByRole('alert')).toBeInTheDocument();
  });

  it('takes, finishes and reports tasks', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      [`GET ${P}/order`]: order,
      [`GET ${P}`]: project(),
      [`GET ${P}/order/tasks`]: page([
        task(),
        task({ id: 'T2', recipient: 'Bob', status: 'claimed', assignee_id: 'kc-1' }),
        task({ id: 'T3', recipient: 'Cléo', status: 'failed', reason: 'Fil cassé', file_id: 'F' }),
      ]),
      [`POST ${P}/order/tasks/actions`]: page([]),
    });
    render(`/app/orders?panel=todo&id=${PROJECT_ID}&operation=O2`);
    const panel = await screen.findByRole('dialog');
    expect(await within(panel).findByText('Fil cassé')).toBeInTheDocument();
    expect(within(panel).getAllByText('Fichier à préparer')).toHaveLength(2);
    const sent = () => api.find(`POST ${P}/order/tasks/actions`).at(-1)?.body;

    await user.click(within(panel).getByRole('checkbox', { name: /Ada/ }));
    await user.click(within(panel).getByRole('button', { name: 'Je prends (1)' }));
    await waitFor(() => expect(sent()).toMatchObject({ action: 'claim', ids: ['T1'] }));

    await user.click(within(panel).getByRole('checkbox', { name: /Bob/ }));
    await user.click(within(panel).getByRole('button', { name: 'Libérer' }));
    await waitFor(() => expect(sent()).toMatchObject({ action: 'release', ids: ['T2'] }));

    await user.click(within(panel).getByRole('checkbox', { name: /Ada/ }));
    await user.click(within(panel).getByRole('button', { name: 'Terminé (1)' }));
    await waitFor(() => expect(sent()).toMatchObject({ action: 'done' }));

    await user.click(within(panel).getByRole('checkbox', { name: /Ada/ }));
    await user.click(within(panel).getByRole('button', { name: 'Signaler un raté' }));
    await user.click(within(panel).getByRole('button', { name: 'Annuler' }));
    await user.click(within(panel).getByRole('button', { name: 'Signaler un raté' }));
    await user.type(within(panel).getByRole('textbox'), 'Tache');
    await user.click(within(panel).getByRole('button', { name: 'Signaler' }));
    await waitFor(() => expect(sent()).toMatchObject({ action: 'fail', reason: 'Tache' }));
  });

  it('attaches and downloads the file of one garment', async () => {
    const user = userEvent.setup();
    const open = vi.fn();
    vi.stubGlobal('open', open);
    const api = mockApi({
      [`GET ${P}/order`]: order,
      [`GET ${P}`]: project(),
      [`GET ${P}/order/tasks`]: page([task(), task({ id: 'T2', file_id: 'F2' })]),
      'POST /v1/files': { id: 'F-new' },
      [`PUT ${P}/order/tasks/T1/file`]: task({ file_id: 'F-new' }),
      'GET /v1/files/F2/url': { url: 'https://files.example/quote.dst' },
      'GET /v1/files/F-machine/url': { url: 'https://files.example/logo.dst' },
    });
    render(`/app/orders?panel=todo&id=${PROJECT_ID}&operation=O2`);
    const panel = await screen.findByRole('dialog');
    await user.click(await within(panel).findByRole('button', { name: 'Fichier de ce vêtement' }));
    await waitFor(() => expect(open).toHaveBeenCalled());
    await user.click(within(panel).getByRole('button', { name: 'Fiche de production' }));
    const attach = within(panel).getByRole('button', { name: 'Joindre son fichier' });
    await waitFor(() => expect(attach).toBeEnabled());
    const input = panel.querySelector('input[type="file"]') as HTMLInputElement;
    await user.upload(input, new File(['x'], 'quote.dst'));
    await waitFor(() =>
      expect(api.find(`PUT ${P}/order/tasks/T1/file`).at(-1)?.body).toEqual({ file_id: 'F-new' }),
    );
  });
});
