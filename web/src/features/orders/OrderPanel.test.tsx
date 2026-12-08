import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Toaster } from '../../components/toast';
import { mockApi, noContent, page } from '../../test/app';
import { chooseOption } from '../../test/fields';
import { article, summary } from '../../test/orderFixtures';
import { PROJECT_ID, project } from '../../test/projectFixtures';
import { renderWithRouter } from '../../test/router';
import { OrderPanel } from './OrderPanel';

afterEach(() => {
  vi.unstubAllGlobals();
});

const P = `/v1/projects/${PROJECT_ID}`;
const base = { [`GET ${P}`]: project(), 'GET /v1/files': page([{ id: 'F1', name: 'logo.dst' }]) };

const render = (tab: string) =>
  renderWithRouter(
    <>
      <OrderPanel />
      <Toaster />
    </>,
    { url: `/app/orders?panel=order&id=${PROJECT_ID}&tab=${tab}` },
  );

const item = (id: string, recipient: string, status: string) => ({
  id,
  article_id: 'A1',
  recipient,
  size: 'M',
  texts: {},
  status,
});

async function confirmDialog(user: ReturnType<typeof userEvent.setup>) {
  await user.click(await screen.findByRole('button', { name: 'Confirmer' }));
}

describe('OrderPanel', () => {
  it('shows the progress and starts the production', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...base,
      [`GET ${P}/order`]: summary(),
      [`POST ${P}/status`]: project({ status: 'in_progress' }),
    });
    render('progress');
    expect(await screen.findByText('Pull Noir')).toBeInTheDocument();
    expect(screen.getByText("Rien à faire pour l'instant.")).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Lancer la production' }));
    await waitFor(() => expect(api.find(`POST ${P}/status`)).toHaveLength(1));
  });

  it('lists, adds, hands over and removes garments', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...base,
      [`GET ${P}/order`]: summary({ status: 'in_progress' }),
      [`GET ${P}/order/items`]: page(
        [item('I1', 'Ada', 'finished'), item('I2', 'Bob', 'not_started')],
        'next',
      ),
      [`POST ${P}/order/items`]: page([]),
      [`POST ${P}/order/items/I1/handover`]: item('I1', 'Ada', 'given'),
      [`DELETE ${P}/order/items/I2`]: () => noContent(),
    });
    render('items');
    expect((await screen.findAllByText('Ada')).length).toBeGreaterThan(0);
    await user.type(screen.getByRole('textbox', { name: 'Chercher un nom ou un texte' }), 'ad');
    await chooseOption(user, 'Statut', 'Terminé');
    await user.click(await screen.findByRole('button', { name: 'Afficher plus' }));
    await user.click(screen.getAllByRole('button', { name: 'Remettre' })[0] as HTMLElement);
    await waitFor(() => expect(api.find(`POST ${P}/order/items/I1/handover`)).toHaveLength(1));
    await user.click(screen.getAllByRole('button', { name: 'Retirer' })[0] as HTMLElement);
    await confirmDialog(user);
    await waitFor(() => expect(api.find(`DELETE ${P}/order/items/I2`)).toHaveLength(1));

    await user.click(screen.getByRole('button', { name: 'Ajouter un vêtement' }));
    const dialog = (await screen.findAllByRole('dialog')).at(-1) as HTMLElement;
    await user.type(within(dialog).getByRole('textbox', { name: /Pour qui/ }), 'Cléo');
    await chooseOption(user, 'Taille', 'S');
    await user.type(within(dialog).getByRole('textbox', { name: 'Quote' }), 'Yo');
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() =>
      expect(api.find(`POST ${P}/order/items`).at(-1)?.body).toMatchObject({
        items: [{ recipient: 'Cléo', size: 'S', quantity: 1, texts: { O2: 'Yo' } }],
      }),
    );
  });

  it('edits and removes articles', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...base,
      [`GET ${P}/order`]: summary(),
      [`GET ${P}/order/link`]: { open: false },
      [`PUT ${P}/order/articles/A1`]: article,
      [`DELETE ${P}/order/articles/A1`]: () => noContent(),
      'POST /v1/files': { id: 'F2' },
    });
    render('setup');
    await user.click(await screen.findByRole('button', { name: 'Modifier' }));
    const form = (await screen.findAllByRole('dialog')).at(-1) as HTMLElement;
    const file = form.querySelector('input[type="file"]') as HTMLInputElement;
    await user.upload(file, new File(['x'], 'logo.dst'));
    await user.type(within(form).getByRole('textbox', { name: 'Couleur' }), ' mat');
    await user.click(within(form).getByRole('button', { name: 'Ajouter un marquage' }));
    const remove = within(form).getAllByRole('button', { name: 'Retirer ce marquage' });
    await user.click(remove.at(-1) as HTMLElement);
    await user.click(within(form).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() =>
      expect(api.find(`PUT ${P}/order/articles/A1`).at(-1)?.body).toMatchObject({
        color: 'Noir mat',
        sizes: ['S', 'M'],
        mockup_file_ids: ['F-mockup'],
      }),
    );
    await user.click(await screen.findByRole('button', { name: 'Supprimer' }));
    await confirmDialog(user);
    await waitFor(() => expect(api.find(`DELETE ${P}/order/articles/A1`)).toHaveLength(1));
  });

  it('imports a spreadsheet and manages the client link', async () => {
    const user = userEvent.setup();
    let valid = false;
    const api = mockApi({
      ...base,
      [`GET ${P}/order`]: summary(),
      [`GET ${P}/order/link`]: { open: true, link: { expires_at: '2027-01-06T00:00:00Z' } },
      [`POST ${P}/order/link`]: { open: true, token: 'secret' },
      [`DELETE ${P}/order/link`]: () => noContent(),
      [`POST ${P}/order/import`]: (call: { query: URLSearchParams }) => {
        if (!valid)
          return { items: 0, created: 0, errors: [{ row: 3, column: 'Taille', message: 'oneof' }] };
        return { items: 2, created: call.query.get('dry_run') ? 0 : 2, errors: [] };
      },
    });
    render('setup');
    await screen.findByText('Liste par Excel');
    const input = () => document.querySelector('input[type="file"]') as HTMLInputElement;
    await user.upload(input(), new File(['x'], 'commande.xlsx'));
    expect(await screen.findByText(/Ligne 3, Taille/)).toBeInTheDocument();
    valid = true;
    await user.upload(input(), new File(['y'], 'commande2.xlsx'));
    await user.click(await screen.findByRole('button', { name: 'Importer 2 vêtements' }));
    expect(await screen.findByText('Vêtements importés : 2')).toBeInTheDocument();

    await user.click(await screen.findByRole('button', { name: 'Remplacer le lien' }));
    expect(await screen.findByText(/commande#secret/)).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Fermer le lien' }));
    await waitFor(() => expect(api.find(`DELETE ${P}/order/link`)).toHaveLength(1));
  });

  it('shows managers the time spent, the forecast and the log', async () => {
    mockApi({
      ...base,
      [`GET ${P}/order`]: summary({ status: 'in_progress' }),
      [`GET ${P}/order/stats`]: {
        done: 3,
        remaining: 4,
        failures: 1,
        spent_minutes: 75,
        planned_minutes: 80,
        forecast_minutes: 95,
        operations: [
          {
            operation_id: 'O1',
            article: 'Pull',
            label: 'Logo dos',
            planned: 20,
            average: 26.5,
            samples: 2,
            done: 2,
            remaining: 2,
            failures: 1,
          },
          {
            operation_id: 'O2',
            article: 'Pull',
            label: 'Quote',
            planned: 10,
            average: 0,
            samples: 0,
            done: 1,
            remaining: 2,
            failures: 0,
          },
        ],
        days: [{ day: '2026-12-08', done: 3, minutes: 75 }],
      },
      [`GET ${P}/order/log`]: page(
        [
          {
            id: 'E1',
            item_id: 'I1',
            operation_id: 'O1',
            user_id: 'kc-1',
            type: 'reserve',
            minutes: 0,
            timed: false,
            at: '2026-12-08T10:00:00Z',
          },
        ],
        'next',
      ),
    });
    render('stats');
    expect(await screen.findByText('1 h 35')).toBeInTheDocument();
    expect(screen.getByText('26,5 min')).toBeInTheDocument();
    expect(screen.getByText('pas encore mesuré')).toBeInTheDocument();
    expect(screen.getByText(/3 faits/)).toBeInTheDocument();
    expect(await screen.findByText(/a réservé/)).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Afficher plus' }));
  });
});
