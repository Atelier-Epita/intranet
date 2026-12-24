import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { mockApi, page, problem } from '../../test/app';
import { renderWithRouter } from '../../test/router';
import { category, effective, SELLER } from '../../test/salesFixtures';
import { chooseOption } from '../../test/ui';
import { CatalogueHome } from './CatalogueHome';

const B = '/v1/sales/categories';
const box = (scope: HTMLElement, name: string | RegExp) =>
  within(scope).getByRole('textbox', { name });

describe('category form', () => {
  it('creates a category with an enum attribute', async () => {
    const user = userEvent.setup();
    const api = mockApi({ [`GET ${B}`]: page([]), [`POST ${B}`]: category() });
    renderWithRouter(<CatalogueHome />, {
      url: '/app/sales?modal=category&id=new',
      permissions: SELLER,
    });
    const dialog = await screen.findByRole('dialog', { name: 'Nouvelle catégorie' });
    await user.type(box(dialog, /Nom/), 'Textile');
    await user.click(within(dialog).getByRole('button', { name: 'Ajouter un attribut' }));
    await user.type(box(dialog, "Libellé de l'attribut 1"), 'Taille du col');
    expect(box(dialog, /Clé/)).toHaveValue('taille_du_col');
    await chooseOption(user, 'Type', 'Liste de choix', dialog);
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    expect(within(dialog).getByText('Ce champ est obligatoire.')).toBeInTheDocument();
    await user.type(box(dialog, /Choix possibles/), 'S{Enter}M');
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find(`POST ${B}`)).toHaveLength(1));
    expect(api.find(`POST ${B}`)[0]?.body).toEqual({
      name: 'Textile',
      description: '',
      parent_id: '',
      option_groups: [],
      fields: [],
      defaults: {
        kind: '',
        unit: '',
        vat_rate_bp: null,
        sourcing: '',
        tasks: [],
        pricing: { mode: '', value: 0 },
        cost_vat_rate_bp: null,
      },
      attributes: [
        {
          key: 'taille_du_col',
          label: 'Taille du col',
          type: 'enum',
          required: false,
          options: ['S', 'M'],
        },
      ],
    });
  });

  it('sets options, personalisation and defaults under a parent', async () => {
    const user = userEvent.setup();
    const child = category({ id: 'C2', name: 'Marquage', attributes: [], position: 1 });
    const api = mockApi({
      [`GET ${B}`]: page([category(), child]),
      [`GET ${B}/C1/effective`]: effective({
        fields: [{ key: 'texte', label: 'Citation', type: 'text', required: true }],
        option_groups: [{ category_id: 'C9', name: 'Emballage', required: false, max: 0 }],
        defaults: { unit: 'lot' },
      }),
      [`POST ${B}`]: category(),
    });
    renderWithRouter(<CatalogueHome />, {
      url: '/app/sales?modal=category&id=new',
      permissions: SELLER,
    });
    const dialog = await screen.findByRole('dialog', { name: 'Nouvelle catégorie' });
    await user.type(box(dialog, /^Nom/), 'Sweats');
    await chooseOption(user, 'Catégorie parente', 'Textile', dialog);
    expect(
      await within(dialog).findByRole('button', { name: 'Personnaliser « Taille »' }),
    ).toBeInTheDocument();
    await user.click(within(dialog).getByText("Groupes d'options"));
    expect(await within(dialog).findByText('Emballage')).toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', { name: 'Ajouter un groupe' }));
    await user.click(within(dialog).getByText('Personnalisation'));
    expect(await within(dialog).findByText('Citation')).toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', { name: 'Ajouter un champ' }));
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    expect(within(dialog).getAllByText('Ce champ est obligatoire.')).toHaveLength(2);
    expect(api.find(`POST ${B}`)).toHaveLength(0);
    await chooseOption(user, 'Groupe 1', 'Marquage', dialog);
    await user.type(box(dialog, 'Maximum'), '3');
    await user.type(box(dialog, 'Champ 1'), 'Texte');
    await user.click(within(dialog).getByText('Réglages par défaut'));
    expect(
      await within(dialog).findByRole('button', { name: /Hérité : lot Unité$/ }),
    ).toBeInTheDocument();
    await chooseOption(user, 'TVA à la vente', /5,5/, dialog);
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find(`POST ${B}`)).toHaveLength(1));
    expect(api.find(`POST ${B}`)[0]?.body).toMatchObject({
      name: 'Sweats',
      parent_id: 'C1',
      option_groups: [{ category_id: 'C2', required: false, max: 3 }],
      fields: [{ key: 'texte_2', label: 'Texte', type: 'text', required: false, max_length: 500 }],
      defaults: { kind: '', unit: '', vat_rate_bp: 550, sourcing: '', tasks: [] },
    });
  });

  it('shows a required group covering its own category on the right fields', async () => {
    const user = userEvent.setup();
    const own = category({
      attributes: [],
      option_groups: [{ category_id: 'C2', required: true, max: 0 }],
    });
    mockApi({
      [`GET ${B}`]: page([own, category({ id: 'C2', name: 'Marquage' })]),
      [`GET ${B}/C1`]: own,
      [`PUT ${B}/C1`]: problem(422, 'validation_failed', {
        fields: { parent_id: 'self_required', 'option_groups[0].category_id': 'self_required' },
      }),
    });
    renderWithRouter(<CatalogueHome />, {
      url: '/app/sales?modal=category&id=C1',
      permissions: SELLER,
    });
    const dialog = await screen.findByRole('dialog', { name: 'Textile' });
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    expect(await within(dialog).findAllByText(/ne peut pas contenir l'article/)).toHaveLength(2);
  });

  it('locks existing keys and reports schema conflicts', async () => {
    const user = userEvent.setup();
    mockApi({
      [`GET ${B}`]: page([category()]),
      [`GET ${B}/C1`]: category(),
      [`PUT ${B}/C1`]: problem(409, 'schema_breaks_products'),
    });
    renderWithRouter(<CatalogueHome />, {
      url: '/app/sales?modal=category&id=C1',
      permissions: SELLER,
    });
    const dialog = await screen.findByRole('dialog', { name: 'Textile' });
    expect(within(dialog).getAllByRole('textbox', { name: /Clé/ })[0]).toBeDisabled();
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    expect(
      await within(dialog).findByText(/rendrait des produits existants invalides/),
    ).toBeInTheDocument();
  });

  it('customises an inherited attribute', async () => {
    const user = userEvent.setup();
    const child = category({ id: 'C2', name: 'Sweats', parent_id: 'C1', attributes: [] });
    const api = mockApi({
      [`GET ${B}`]: page([category(), child]),
      [`GET ${B}/C2`]: child,
      [`GET ${B}/C1/effective`]: effective(),
      [`PUT ${B}/C2`]: child,
    });
    renderWithRouter(<CatalogueHome />, {
      url: '/app/sales?modal=category&id=C2',
      permissions: SELLER,
    });
    const dialog = await screen.findByRole('dialog', { name: 'Sweats' });
    await user.click(
      await within(dialog).findByRole('button', { name: 'Personnaliser « Taille »' }),
    );
    expect(box(dialog, /Clé/)).toBeDisabled();
    await user.type(box(dialog, /Choix possibles/), '{Enter}XXXL');
    await user.click(within(dialog).getByRole('checkbox', { name: /Se choisit à la vente/ }));
    await user.click(within(dialog).getByText('Réglages par défaut'));
    await chooseOption(user, 'Prix de vente', 'Coût + pourcentage', dialog);
    await user.type(box(dialog, /Pourcentage ajouté/), '50');
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find(`PUT ${B}/C2`)).toHaveLength(1));
    expect(api.find(`PUT ${B}/C2`)[0]?.body).toMatchObject({
      attributes: [{ key: 'size', options: ['S', 'M', 'XXXL'], variant: true }],
      defaults: { pricing: { mode: 'percent', value: 5000 } },
    });
  });

  it('restores a deleted category', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      [`GET ${B}`]: (c: { query: URLSearchParams }) =>
        page(
          c.query.get('deleted')
            ? [category({ id: 'C9', name: 'Ancienne', deleted_at: '2026-01-02T00:00:00Z' })]
            : [category()],
        ),
      [`POST ${B}/C9/restore`]: category(),
    });
    renderWithRouter(<CatalogueHome />, { url: '/app/sales', permissions: SELLER });
    await user.click(await screen.findByRole('button', { name: 'Catégories supprimées' }));
    const trash = await screen.findByRole('dialog', { name: 'Catégories supprimées' });
    await within(trash).findByRole('rowheader', { name: 'Ancienne' });
    await user.click(within(trash).getByRole('button', { name: /Actions/ }));
    await user.click(await screen.findByRole('menuitem', { name: 'Restaurer' }));
    const restore = await screen.findByRole('dialog', { name: /Restaurer la catégorie/ });
    await user.click(within(restore).getByRole('button', { name: 'Restaurer' }));
    await waitFor(() => expect(api.find(`POST ${B}/C9/restore`)).toHaveLength(1));
  });
});
