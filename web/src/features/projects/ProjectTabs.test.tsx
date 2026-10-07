import { fireEvent, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { mockApi, noContent, page, problem, renderApp } from '../../test/app';
import { need, PROJECT_ID, product, project } from '../../test/projectFixtures';
import { CostsTab, costInput } from './CostsTab';
import { NeedsTab, needInput } from './NeedsTab';
import { ProductsTab, productInput } from './ProductsTab';

afterEach(() => {
  vi.unstubAllGlobals();
});

const P = `/v1/projects/${PROJECT_ID}`;

describe('form helpers', () => {
  it('validates needs, products and costs', () => {
    const n = {
      kind: 'outil' as const,
      description: '',
      quantity: '0',
      unit: 'x'.repeat(17),
      status: 'demande' as const,
    };
    expect(needInput(n).errors).toEqual({
      description: 'required',
      quantity: 'invalid',
      unit: 'max',
    });
    expect(needInput({ ...n, description: ' Scie ', quantity: '1,5', unit: '' }).input).toEqual({
      kind: 'outil',
      description: 'Scie',
      quantity: 1.5,
      unit: undefined,
      status: 'demande',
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

describe('NeedsTab', () => {
  it('lists, filters, creates, edits and removes needs', async () => {
    const api = mockApi({
      [`GET ${P}/needs`]: page([need()]),
      [`POST ${P}/needs`]: need({ id: 'N2' }),
      [`PATCH ${P}/needs/N1`]: need({ status: 'commande' }),
      [`DELETE ${P}/needs/N1`]: noContent(),
    });
    renderApp(<NeedsTab project={project()} />);
    expect(await screen.findByText('Contreplaqué 5 mm')).toBeInTheDocument();
    fireEvent.change(screen.getAllByLabelText('Statut')[0] as HTMLElement, {
      target: { value: 'commande' },
    });
    await waitFor(() =>
      expect(api.find(`GET ${P}/needs`).at(-1)?.query.get('status')).toBe('commande'),
    );

    await userEvent.click(screen.getByRole('button', { name: 'Ajouter un besoin' }));
    await userEvent.click(screen.getByRole('button', { name: 'Enregistrer' }));
    expect(screen.getByText('Ce champ est obligatoire.')).toBeInTheDocument();
    await userEvent.type(screen.getByLabelText(/^Description/), 'Vis M3');
    fireEvent.change(screen.getByLabelText('Type'), { target: { value: 'consommable' } });
    await userEvent.click(screen.getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find(`POST ${P}/needs`)).toHaveLength(1));
    expect(api.find(`POST ${P}/needs`)[0]?.body).toMatchObject({
      kind: 'consommable',
      quantity: 1,
    });

    await userEvent.click(
      await screen.findByRole('button', { name: 'Modifier « Contreplaqué 5 mm »' }),
    );
    await userEvent.click(screen.getByRole('button', { name: 'Annuler' }));
    await userEvent.click(screen.getByRole('button', { name: 'Modifier « Contreplaqué 5 mm »' }));
    await userEvent.click(screen.getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find(`PATCH ${P}/needs/N1`)).toHaveLength(1));

    await userEvent.click(await screen.findByRole('button', { name: 'Retirer' }));
    await userEvent.click(screen.getByRole('button', { name: /Confirmer/ }));
    await waitFor(() => expect(api.find(`DELETE ${P}/needs/N1`)).toHaveLength(1));
  });

  it('is read-only without the capability', async () => {
    mockApi({ [`GET ${P}/needs`]: page([]) });
    renderApp(<NeedsTab project={project({ capabilities: {} })} />);
    expect(await screen.findByText('Aucun besoin.')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Ajouter un besoin' })).not.toBeInTheDocument();
  });
});

describe('ProductsTab', () => {
  it('creates, edits and removes products', async () => {
    const api = mockApi({
      [`GET ${P}/products`]: page([product({ notes: 'PLA' })]),
      [`POST ${P}/products`]: problem(422, 'validation', { fields: { name: 'max' } }),
      [`PATCH ${P}/products/P1`]: product({ done_quantity: 2 }),
      [`DELETE ${P}/products/P1`]: noContent(),
    });
    renderApp(<ProductsTab project={project()} />);
    expect(await screen.findByText('1 / 4 réalisés')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Ajouter un produit' }));
    await userEvent.type(screen.getByRole('textbox', { name: /^Produit/ }), 'Tête');
    await userEvent.click(screen.getByRole('button', { name: 'Enregistrer' }));
    expect(await screen.findByText('Valeur trop longue.')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Annuler' }));

    await userEvent.click(screen.getByRole('button', { name: 'Modifier « Bras articulé »' }));
    const done = screen.getByLabelText('Réalisés');
    await userEvent.clear(done);
    await userEvent.type(done, '9');
    await userEvent.click(screen.getByRole('button', { name: 'Enregistrer' }));
    expect(screen.getByText('Valeur invalide.')).toBeInTheDocument();
    await userEvent.clear(done);
    await userEvent.type(done, '2');
    await userEvent.click(screen.getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find(`PATCH ${P}/products/P1`)).toHaveLength(1));
    await userEvent.click(await screen.findByRole('button', { name: 'Retirer' }));
    await userEvent.click(screen.getByRole('button', { name: /Confirmer/ }));
    await waitFor(() => expect(api.find(`DELETE ${P}/products/P1`)).toHaveLength(1));
  });
});

describe('CostsTab', () => {
  it('shows the aggregated costs and manages manual entries', async () => {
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
          lines: [{ item_id: 'i1', name: 'Fil PLA', unit: 'g', quantity: 500, cost_cents: 1000 }],
        },
        purchases: { available: false, total_cents: 0 },
      },
      [`GET ${P}/costs/entries`]: page([entry]),
      [`POST ${P}/costs/entries`]: entry,
      [`PATCH ${P}/costs/entries/C1`]: entry,
      [`DELETE ${P}/costs/entries/C1`]: noContent(),
    });
    renderApp(<CostsTab project={project()} />);
    expect(await screen.findByText('Fil PLA')).toBeInTheDocument();
    expect(screen.getByText('Non disponible')).toBeInTheDocument();
    expect(await screen.findByText('Peinture')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Ajouter une dépense' }));
    await userEvent.type(screen.getByLabelText(/^Libellé/), 'Vis');
    await userEvent.type(screen.getByLabelText(/^Montant/), '3,20');
    await userEvent.click(screen.getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find(`POST ${P}/costs/entries`)).toHaveLength(1));
    expect(api.find(`POST ${P}/costs/entries`)[0]?.body).toMatchObject({ amount_cents: 320 });
    await userEvent.click(await screen.findByRole('button', { name: 'Modifier « Peinture »' }));
    expect(screen.getByLabelText(/^Montant/)).toHaveValue('12.50');
    await userEvent.click(screen.getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find(`PATCH ${P}/costs/entries/C1`)).toHaveLength(1));
    await userEvent.click(await screen.findByRole('button', { name: 'Retirer' }));
    await userEvent.click(screen.getByRole('button', { name: /Confirmer/ }));
    await waitFor(() => expect(api.find(`DELETE ${P}/costs/entries/C1`)).toHaveLength(1));
  });
});
