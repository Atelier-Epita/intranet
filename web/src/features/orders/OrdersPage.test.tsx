import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Toaster } from '../../components/toast';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page, problem } from '../../test/app';
import { chooseOption } from '../../test/fields';
import { counts, garment, marking } from '../../test/orderFixtures';
import { PROJECT_ID, project } from '../../test/projectFixtures';
import { renderWithRouter } from '../../test/router';
import { elapsed } from './MarkingCard';
import { OrdersPage } from './OrdersPage';
import { parseOrdersSearch } from './overlays';
import { duration } from './shared';

afterEach(() => {
  vi.unstubAllGlobals();
});

const P = `/v1/projects/${PROJECT_ID}`;
const render = (url: string, permissions: string[] = []) =>
  renderWithRouter(
    <>
      <OrdersPage />
      <Toaster />
    </>,
    { url, permissions: [Permissions.projectsCreate, Permissions.ordersProduce, ...permissions] },
  );

const rows = page([
  { project_id: PROJECT_ID, name: 'Sweats BDE', status: 'in_progress', ...counts() },
  { project_id: 'P2', name: 'Autre', status: 'in_progress', ...counts() },
]);
const none = { garment: null };
const url = `/app/orders?panel=garment&id=${PROJECT_ID}&item=I1`;

describe('orders helpers', () => {
  it('keeps the known search parameters and formats durations', () => {
    expect(parseOrdersSearch({ view: 'orders', item: 'I1', nope: 'x' })).toEqual({
      view: 'orders',
      item: 'I1',
    });
    const t = ((key: string) => key) as never;
    expect([duration(5, t), duration(60, t), duration(80, t)]).toEqual([
      'orders.minutes',
      'orders.hours',
      'orders.hoursMinutes',
    ]);
  });

  it('only prefills a time that can mean the work', () => {
    const now = Date.parse('2026-12-08T12:00:00Z');
    expect(elapsed('2026-12-08T11:35:00Z', now)).toBe('25');
    expect(elapsed('2026-12-07T11:35:00Z', now)).toBe('');
    expect(elapsed('2026-12-08T12:00:00Z', now)).toBe('');
    expect(elapsed(undefined, now)).toBe('');
  });
});

describe('OrdersPage', () => {
  it('lists the garments left to pick, filters them, then the orders', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      'GET /v1/projects/orders/reservation': none,
      'GET /v1/projects/orders/garments': page([garment()], 'next'),
      'GET /v1/projects/orders': rows,
      'GET /v1/projects/orders/stats': {
        techniques: [
          { technique: 'flex', zone: 'heart', samples: 3, average: 12.5, planned: 10, done: 3 },
        ],
      },
    });
    render('/app/orders');
    expect(await screen.findByText('Ada')).toBeInTheDocument();
    expect(screen.getByText('« Salut »')).toBeInTheDocument();
    expect(screen.getByText('Fichier à préparer')).toBeInTheDocument();
    await user.type(screen.getByRole('textbox', { name: 'Chercher un nom ou un texte' }), 'ad');
    await chooseOption(user, 'Technique', 'Flocage');
    await chooseOption(user, 'Commande', 'Autre');
    await waitFor(() =>
      expect(api.find('GET /v1/projects/orders/garments').at(-1)?.query.toString()).toContain(
        'project=P2',
      ),
    );
    await user.click(await screen.findByRole('button', { name: 'Afficher plus' }));
    await user.click(screen.getByRole('tab', { name: 'Commandes' }));
    expect(await screen.findByText('Sweats BDE')).toBeInTheDocument();
    expect(await screen.findByText('12,5 min')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Nouvelle commande' }));
    expect(await screen.findByRole('button', { name: 'Créer la commande' })).toBeInTheDocument();
  });

  it('says when there is nothing to do, and reports a failing list', async () => {
    const user = userEvent.setup();
    mockApi({
      'GET /v1/projects/orders/reservation': none,
      'GET /v1/projects/orders/garments': page([]),
      'GET /v1/projects/orders': () => problem(503, 'service_unavailable'),
    });
    render('/app/orders');
    expect(await screen.findByText('Rien à faire pour le moment')).toBeInTheDocument();
    await user.click(screen.getByRole('tab', { name: 'Commandes' }));
    expect(await screen.findByRole('alert')).toBeInTheDocument();
  });

  it('reserves a garment from its sheet', async () => {
    const user = userEvent.setup();
    const open = vi.fn();
    vi.stubGlobal('open', open);
    const api = mockApi({
      'GET /v1/projects/orders/reservation': none,
      'GET /v1/projects/orders/garments': page([]),
      'GET /v1/projects/orders': page([]),
      [`GET ${P}/order/items/I1`]: garment(),
      [`GET ${P}`]: project(),
      [`POST ${P}/order/items/I1/reserve`]: () => noContent(),
      'GET /v1/files/F-sheet/url': { url: 'https://files.example/fiche.pdf' },
      'GET /v1/files/F-machine/url': { url: 'https://files.example/logo.dst' },
    });
    render(url);
    const sheet = await screen.findByRole('dialog');
    expect(await within(sheet).findByText('Salut')).toBeInTheDocument();
    expect(within(sheet).getByText('Fil blanc')).toBeInTheDocument();
    expect(within(sheet).queryByRole('button', { name: 'Terminé' })).not.toBeInTheDocument();
    await user.click(within(sheet).getByRole('button', { name: 'Fiche de production' }));
    await user.click(within(sheet).getByRole('button', { name: 'Fichier machine' }));
    await waitFor(() => expect(open).toHaveBeenCalledTimes(2));
    await user.click(within(sheet).getByRole('button', { name: 'Réserver ce vêtement' }));
    await waitFor(() => expect(api.find(`POST ${P}/order/items/I1/reserve`)).toHaveLength(1));
  });

  it('reports the markings of the reserved garment and releases it', async () => {
    const user = userEvent.setup();
    const mine = garment({
      status: 'partial',
      reserved_by: 'kc-1',
      step_at: new Date(Date.now() - 25 * 60_000).toISOString(),
      history: [
        {
          id: 'E1',
          item_id: 'I1',
          task_id: 'T1',
          user_id: 'kc-2',
          type: 'done',
          minutes: 18,
          timed: true,
          comment: 'Fil blanc posé',
          void: true,
          at: '2026-12-08T10:00:00Z',
        },
      ],
      markings: [
        marking({ status: 'done', assignee_id: 'kc-1' }),
        marking({ id: 'T2', status: 'claimed', assignee_id: 'kc-1' }),
      ],
    });
    const api = mockApi({
      'GET /v1/projects/orders/reservation': { garment: mine },
      'GET /v1/projects/orders/garments': page([]),
      'GET /v1/projects/orders': page([]),
      [`GET ${P}/order/items/I1`]: mine,
      [`POST ${P}/order/tasks/actions`]: page([]),
      [`DELETE ${P}/order/items/I1/reserve`]: () => noContent(),
    });
    render(url);
    const sheet = await screen.findByRole('dialog');
    expect(await within(sheet).findByText('Fil blanc posé')).toBeInTheDocument();
    expect(within(sheet).getByText('Un membre')).toBeInTheDocument();
    const sent = () => api.find(`POST ${P}/order/tasks/actions`).at(-1)?.body;

    await user.click(within(sheet).getByRole('button', { name: 'Annuler « terminé »' }));
    await waitFor(() => expect(sent()).toMatchObject({ action: 'reopen', ids: ['T1'] }));

    await user.click(within(sheet).getByRole('button', { name: 'Terminé' }));
    expect(within(sheet).getByRole('textbox', { name: 'Temps passé (minutes)' })).toHaveValue('25');
    await user.click(within(sheet).getByRole('button', { name: 'Valider' }));
    await waitFor(() => expect(sent()).toMatchObject({ action: 'done', minutes: 25 }));

    await user.click(await within(sheet).findByRole('button', { name: 'Raté' }));
    await user.click(within(sheet).getByRole('button', { name: 'Annuler' }));
    await user.click(within(sheet).getByRole('button', { name: 'Raté' }));
    await user.type(within(sheet).getByRole('textbox', { name: "Que s'est-il passé ?" }), 'Tache');
    await user.click(within(sheet).getByRole('button', { name: 'Signaler le raté' }));
    await waitFor(() => expect(sent()).toMatchObject({ action: 'fail', reason: 'Tache' }));

    await user.click(within(sheet).getByRole('button', { name: 'Libérer' }));
    await waitFor(() => expect(api.find(`DELETE ${P}/order/items/I1/reserve`)).toHaveLength(1));
  });

  it('allows one garment at a time and shows who holds another', async () => {
    const user = userEvent.setup();
    mockApi({
      'GET /v1/projects/orders/reservation': {
        garment: garment({ id: 'I9', recipient: 'Linus', reserved_by: 'kc-1' }),
      },
      'GET /v1/projects/orders/garments': page([]),
      'GET /v1/projects/orders': page([]),
      [`GET ${P}/order/items/I1`]: garment(),
      [`GET ${P}/order/items/I9`]: garment({ id: 'I9', recipient: 'Linus', reserved_by: 'kc-2' }),
      [`GET ${P}`]: project(),
    });
    render(url);
    const sheet = await screen.findByRole('dialog');
    expect(await within(sheet).findByText(/déjà un vêtement en cours/)).toBeInTheDocument();
    await user.click(within(sheet).getByRole('button', { name: 'Voir mon vêtement' }));
    expect(await screen.findByText(/Réservé par/)).toBeInTheDocument();
  });

  it('attaches and downloads the file of one garment', async () => {
    const user = userEvent.setup();
    const open = vi.fn();
    vi.stubGlobal('open', open);
    const personal = (id: string, file?: string) => marking({ id, text: 'Salut', file_id: file });
    const api = mockApi({
      'GET /v1/projects/orders/reservation': none,
      'GET /v1/projects/orders/garments': page([]),
      'GET /v1/projects/orders': page([]),
      [`GET ${P}/order/items/I1`]: garment({ markings: [personal('T1'), personal('T2', 'F2')] }),
      [`GET ${P}`]: project(),
      'POST /v1/files': { id: 'F-new' },
      [`PUT ${P}/order/tasks/T1/file`]: marking(),
      'GET /v1/files/F2/url': { url: 'https://files.example/quote.dst' },
    });
    render(url);
    const sheet = await screen.findByRole('dialog');
    await user.click(await within(sheet).findByRole('button', { name: 'Fichier de ce vêtement' }));
    await waitFor(() => expect(open).toHaveBeenCalled());
    const attach = within(sheet).getByRole('button', { name: 'Joindre son fichier' });
    await waitFor(() => expect(attach).toBeEnabled());
    const input = sheet.querySelector('input[type="file"]') as HTMLInputElement;
    await user.upload(input, new File(['x'], 'quote.dst'));
    await waitFor(() =>
      expect(api.find(`PUT ${P}/order/tasks/T1/file`).at(-1)?.body).toEqual({ file_id: 'F-new' }),
    );
  });
});
