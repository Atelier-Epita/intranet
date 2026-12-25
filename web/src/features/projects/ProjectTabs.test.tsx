import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { mockApi, noContent, page, problem } from '../../test/app';
import { need, PROJECT_ID, product, project } from '../../test/projectFixtures';
import { renderWithRouter } from '../../test/router';
import { chooseOption } from '../../test/ui';
import { CostsTab, costInput } from './CostsTab';
import { NeedsTab, needInput } from './NeedsTab';
import { ProductsTab, productInput } from './ProductsTab';

const P = `/v1/projects/${PROJECT_ID}`;

describe('form helpers', () => {
  it('validates needs, products and costs', () => {
    const n = {
      kind: 'tool' as const,
      description: '',
      quantity: '0',
      unit: 'x'.repeat(17),
      status: 'requested' as const,
    };
    expect(needInput(n).errors).toEqual({
      description: 'required',
      quantity: 'invalid',
      unit: 'max',
    });
    expect(needInput({ ...n, description: ' Scie ', quantity: '1,5', unit: '' }).input).toEqual({
      kind: 'tool',
      description: 'Scie',
      quantity: 1.5,
      unit: undefined,
      status: 'requested',
    });
    expect(productInput({ name: '', quantity: '0', done_quantity: '2', notes: '' }).errors).toEqual(
      {
        name: 'required',
        quantity: 'invalid',
        done_quantity: 'invalid',
      },
    );
    expect(costInput({ label: '', amount: '0', date: 'x' }).errors).toEqual({
      label: 'required',
      amount_cents: 'invalid',
      date: 'datetime',
    });
    expect(costInput({ label: 'Vis', amount: '-2,5', date: '2026-10-01' }).input).toEqual({
      label: 'Vis',
      amount_cents: -250,
      currency: 'EUR',
      date: '2026-10-01',
    });
  });
});

const URL = '/app/projects';

/** Opens the row menu of `row` and picks `action`. */
async function rowAction(user: ReturnType<typeof userEvent.setup>, row: string, action: string) {
  const cell = await screen.findByText(row);
  const tr = cell.closest('[role="row"]') as HTMLElement;
  await user.click(within(tr).getByRole('button', { name: 'Actions' }));
  await user.click(await screen.findByRole('menuitem', { name: action }));
}

async function confirmRemove(user: ReturnType<typeof userEvent.setup>) {
  const dialog = await screen.findByRole('dialog', { name: /^Supprimer « / });
  await user.click(within(dialog).getByRole('button', { name: 'Retirer' }));
}

describe('NeedsTab', () => {
  it('lists, filters, creates, edits and removes needs', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      [`GET ${P}/needs`]: page([need()]),
      [`POST ${P}/needs`]: need({ id: 'N2' }),
      [`PATCH ${P}/needs/N1`]: need({ status: 'ordered' }),
      [`DELETE ${P}/needs/N1`]: noContent(),
    });
    renderWithRouter(<NeedsTab project={project()} />, { url: URL });
    expect(await screen.findByText('Contreplaqué 5 mm')).toBeInTheDocument();
    await chooseOption(user, 'Statut', 'Commandé');
    await waitFor(() =>
      expect(api.find(`GET ${P}/needs`).at(-1)?.query.get('status')).toBe('ordered'),
    );

    await user.click(screen.getByRole('button', { name: 'Ajouter un besoin' }));
    const dialog = await screen.findByRole('dialog', { name: 'Ajouter un besoin' });
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    expect(within(dialog).getByText('Ce champ est obligatoire.')).toBeInTheDocument();
    await user.type(within(dialog).getByRole('textbox', { name: 'Description' }), 'Vis M3');
    await chooseOption(user, 'Type', 'Consommable');
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find(`POST ${P}/needs`)).toHaveLength(1));
    expect(api.find(`POST ${P}/needs`)[0]?.body).toMatchObject({
      kind: 'consumable',
      quantity: 1,
    });
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());

    await rowAction(user, 'Contreplaqué 5 mm', 'Modifier');
    const edit = await screen.findByRole('dialog', { name: 'Modifier le besoin' });
    await user.click(within(edit).getByRole('button', { name: 'Annuler' }));
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    await user.click(screen.getByText('Contreplaqué 5 mm'));
    await user.click(
      within(await screen.findByRole('dialog')).getByRole('button', { name: 'Enregistrer' }),
    );
    await waitFor(() => expect(api.find(`PATCH ${P}/needs/N1`)).toHaveLength(1));
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());

    await rowAction(user, 'Contreplaqué 5 mm', 'Retirer');
    await confirmRemove(user);
    await waitFor(() => expect(api.find(`DELETE ${P}/needs/N1`)).toHaveLength(1));
  });

  it('is read-only without the capability', async () => {
    mockApi({ [`GET ${P}/needs`]: page([]) });
    renderWithRouter(<NeedsTab project={project({ capabilities: {} })} />, { url: URL });
    expect(await screen.findByText('Aucun besoin.')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Ajouter un besoin' })).not.toBeInTheDocument();
  });
});

describe('ProductsTab', () => {
  it('creates, edits and removes products', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      [`GET ${P}/products`]: page([product({ notes: 'PLA' })]),
      [`POST ${P}/products`]: problem(422, 'validation', { fields: { name: 'max' } }),
      [`PATCH ${P}/products/P1`]: product({ done_quantity: 2 }),
      [`DELETE ${P}/products/P1`]: noContent(),
    });
    renderWithRouter(<ProductsTab project={project()} />, { url: URL });
    expect(await screen.findByText('1 / 4 réalisés')).toBeInTheDocument();
    expect(screen.getByRole('progressbar', { name: 'Bras articulé' })).toHaveAttribute(
      'aria-valuenow',
      '1',
    );
    await user.click(screen.getByRole('button', { name: 'Ajouter un produit' }));
    const dialog = await screen.findByRole('dialog', { name: 'Ajouter un produit' });
    await user.type(within(dialog).getByRole('textbox', { name: 'Produit' }), 'Tête');
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    expect(await screen.findByText('Valeur trop longue.')).toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', { name: 'Annuler' }));
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());

    await rowAction(user, 'Bras articulé', 'Modifier');
    const edit = await screen.findByRole('dialog', { name: 'Modifier le produit' });
    const done = within(edit).getByRole('spinbutton', { name: 'Réalisés' });
    await user.clear(done);
    await user.type(done, '9');
    await user.click(within(edit).getByRole('button', { name: 'Enregistrer' }));
    expect(within(edit).getByText('Valeur invalide.')).toBeInTheDocument();
    await user.clear(done);
    await user.type(done, '2');
    await user.click(within(edit).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find(`PATCH ${P}/products/P1`)).toHaveLength(1));
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    await rowAction(user, 'Bras articulé', 'Retirer');
    await confirmRemove(user);
    await waitFor(() => expect(api.find(`DELETE ${P}/products/P1`)).toHaveLength(1));
  });
});

describe('CostsTab', () => {
  it('shows the aggregated costs and manages manual entries', async () => {
    const user = userEvent.setup();
    const entry = {
      id: 'C1',
      project_id: PROJECT_ID,
      label: 'Peinture',
      amount_cents: 1250,
      currency: 'EUR',
      date: '2026-10-01',
      created_by: 'kc-1',
      created_at: 'x',
      updated_at: 'x',
    };
    const api = mockApi({
      [`GET ${P}/costs`]: {
        project_id: PROJECT_ID,
        currency: 'EUR',
        total_cents: 2250,
        manual: { total_cents: 1250, count: 1 },
        inventory: {
          available: true,
          total_cents: 1000,
          lines: [
            { item_id: 'i1', name: 'Fil PLA', unit: 'g', quantity: 500, cost_cents: 1000 },
            { item_id: 'i2', name: 'Résine', unit: 'g', quantity: 20 },
          ],
        },
        purchases: { available: false, total_cents: 0 },
      },
      [`GET ${P}/costs/entries`]: page([entry]),
      [`POST ${P}/costs/entries`]: entry,
      [`PATCH ${P}/costs/entries/C1`]: entry,
      [`DELETE ${P}/costs/entries/C1`]: noContent(),
    });
    renderWithRouter(<CostsTab project={project()} />, { url: URL });
    expect(await screen.findByText('Fil PLA')).toBeInTheDocument();
    expect(screen.getByRole('row', { name: /Résine/ })).toHaveTextContent('—');
    expect(screen.getByText('Non disponible')).toBeInTheDocument();
    expect(await screen.findByText('Peinture')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Ajouter une dépense' }));
    const dialog = await screen.findByRole('dialog', { name: 'Ajouter une dépense' });
    await user.type(within(dialog).getByRole('textbox', { name: 'Libellé' }), 'Vis');
    await user.type(within(dialog).getByRole('textbox', { name: 'Montant (€)' }), '3,20');
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find(`POST ${P}/costs/entries`)).toHaveLength(1));
    expect(api.find(`POST ${P}/costs/entries`)[0]?.body).toMatchObject({ amount_cents: 320 });
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    await rowAction(user, 'Peinture', 'Modifier');
    const edit = await screen.findByRole('dialog', { name: 'Modifier la dépense' });
    expect(within(edit).getByRole('textbox', { name: 'Montant (€)' })).toHaveValue('12.50');
    await user.click(within(edit).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find(`PATCH ${P}/costs/entries/C1`)).toHaveLength(1));
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    await rowAction(user, 'Peinture', 'Retirer');
    await confirmRemove(user);
    await waitFor(() => expect(api.find(`DELETE ${P}/costs/entries/C1`)).toHaveLength(1));
  });
});
