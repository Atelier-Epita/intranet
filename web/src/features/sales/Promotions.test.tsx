import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page, problem } from '../../test/app';
import { chooseOption } from '../../test/fields';
import { currentSearch, renderWithRouter } from '../../test/router';
import { category, product, promotion, SELLER } from '../../test/salesFixtures';
import { PromotionsPage } from './PromotionsPage';

vi.setConfig({ testTimeout: 90_000 });

afterEach(() => {
  vi.unstubAllGlobals();
  vi.clearAllMocks();
});

const B = '/v1/sales';
const box = (scope: HTMLElement, name: string | RegExp) =>
  within(scope).getByRole('textbox', { name });

describe('PromotionsPage', () => {
  it('lists promotions and filters them', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      [`GET ${B}/promotions`]: page([
        promotion(),
        promotion({
          id: 'PR2',
          name: 'Été',
          code: '',
          kind: 'fixed',
          value: 500,
          active: false,
          ends_on: '2026-08-31',
        }),
      ]),
    });
    renderWithRouter(<PromotionsPage />, { permissions: [Permissions.salesPromotionRead] });
    expect(await screen.findByRole('rowheader', { name: /Rentrée/ })).toBeInTheDocument();
    expect(screen.getByText('10 %')).toBeInTheDocument();
    expect(screen.getByText('5,00 €')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Nouvelle promotion' })).not.toBeInTheDocument();
    expect(screen.queryByRole('switch', { name: 'Corbeille' })).not.toBeInTheDocument();
    await user.type(screen.getByRole('searchbox', { name: 'Rechercher une promotion' }), 'rent');
    await chooseOption(user, 'Active', 'Inactive');
    await waitFor(() =>
      expect(
        api.calls.some((c) => c.query.get('q') === 'rent' && c.query.get('active') === 'false'),
      ).toBe(true),
    );
  });

  it('validates then creates a percentage promotion', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      [`GET ${B}/promotions`]: page([]),
      [`POST ${B}/promotions`]: promotion(),
    });
    const { router } = renderWithRouter(<PromotionsPage />, {
      url: '/app/sales/promotions?modal=promotion&id=new',
      permissions: SELLER,
    });
    const dialog = await screen.findByRole('dialog', { name: 'Nouvelle promotion' });
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    expect(within(dialog).getAllByText('Ce champ est obligatoire.').length).toBeGreaterThan(0);
    await user.type(box(dialog, /Nom/), 'Rentrée');
    await user.type(box(dialog, /Code/), 'rentree');
    await user.type(box(dialog, /Pourcentage/), '10');
    await user.type(box(dialog, /Montant minimum/), '50');
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find(`POST ${B}/promotions`)).toHaveLength(1));
    expect(api.find(`POST ${B}/promotions`)[0]?.body).toMatchObject({
      name: 'Rentrée',
      code: 'RENTREE',
      kind: 'percent',
      value: 1000,
      scope: 'order',
      min_order_cents: 5000,
      stacking: 'cumulative',
      active: true,
    });
    await waitFor(() => expect(currentSearch(router)).not.toContain('modal'));
  });

  it('targets categories and shows a server error on a duplicate code', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      [`GET ${B}/promotions`]: page([]),
      [`GET ${B}/categories`]: page([category()]),
      [`POST ${B}/promotions`]: problem(409, 'promotion_exists'),
    });
    renderWithRouter(<PromotionsPage />, {
      url: '/app/sales/promotions?modal=promotion&id=new',
      permissions: SELLER,
    });
    const dialog = await screen.findByRole('dialog', { name: 'Nouvelle promotion' });
    await user.type(box(dialog, /Nom/), 'Textile');
    await user.type(box(dialog, /Pourcentage/), '15');
    await chooseOption(user, 'Portée', 'Catégories');
    await user.click(await within(dialog).findByRole('checkbox', { name: 'Textile' }));
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    expect(
      await within(dialog).findByText('Ce code de promotion est déjà utilisé.'),
    ).toBeInTheDocument();
    expect(api.find(`POST ${B}/promotions`)[0]?.body).toMatchObject({
      scope: 'category',
      category_ids: ['C1'],
    });
  });

  it('targets products by search', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      [`GET ${B}/promotions`]: page([]),
      [`GET ${B}/products`]: page([product()]),
      [`GET ${B}/products/P1`]: product(),
      [`POST ${B}/promotions`]: promotion({ scope: 'product', product_ids: ['P1'] }),
    });
    renderWithRouter(<PromotionsPage />, {
      url: '/app/sales/promotions?modal=promotion&id=new',
      permissions: SELLER,
    });
    const dialog = await screen.findByRole('dialog', { name: 'Nouvelle promotion' });
    await user.type(box(dialog, /Nom/), 'T-shirts');
    await chooseOption(user, 'Type', 'Montant fixe');
    await user.type(box(dialog, /Montant HT/), '2');
    await chooseOption(user, 'Portée', 'Produits');
    const searches = () => api.find(`GET ${B}/products`).length;
    const before = searches();
    await user.type(within(dialog).getByRole('combobox', { name: 'Produits concernés' }), 'tsh');
    // Pick once the search answered: the list is replaced when its result lands.
    await waitFor(() => expect(searches()).toBeGreaterThan(before));
    await user.click(await screen.findByRole('option', { name: /T-shirt brodé/ }));
    // The page behind a popover is hidden from the accessibility tree; close it if it stays open.
    await waitFor(
      () => {
        if (screen.queryByRole('listbox'))
          fireEvent.keyDown(document.activeElement ?? document.body, { key: 'Escape' });
        expect(
          within(dialog).getByRole('button', { name: 'Retirer T-shirt brodé' }),
        ).toBeInTheDocument();
      },
      { timeout: 10_000 },
    );
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find(`POST ${B}/promotions`)).toHaveLength(1));
    expect(api.find(`POST ${B}/promotions`)[0]?.body).toMatchObject({
      kind: 'fixed',
      value: 200,
      scope: 'product',
      product_ids: ['P1'],
    });
  });

  it('shows read-only details without the update right', async () => {
    mockApi({
      [`GET ${B}/promotions`]: page([promotion()]),
      [`GET ${B}/promotions/PR1`]: promotion(),
    });
    renderWithRouter(<PromotionsPage />, {
      url: '/app/sales/promotions?modal=promotion&id=PR1',
      permissions: [Permissions.salesPromotionRead],
    });
    const dialog = await screen.findByRole('dialog', { name: 'Rentrée' });
    expect(box(dialog, /Nom/)).toBeDisabled();
    expect(within(dialog).queryByRole('button', { name: 'Enregistrer' })).not.toBeInTheDocument();
  });

  it('deletes then restores a promotion from the trash', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      [`GET ${B}/promotions`]: (c: { query: URLSearchParams }) =>
        page(
          c.query.get('deleted')
            ? [promotion({ deleted_at: '2026-02-01T00:00:00Z' })]
            : [promotion()],
        ),
      [`DELETE ${B}/promotions/PR1`]: noContent(),
      [`POST ${B}/promotions/PR1/restore`]: promotion(),
    });
    renderWithRouter(<PromotionsPage />, { permissions: SELLER });
    await screen.findByRole('rowheader', { name: /Rentrée/ });
    await user.click(screen.getByRole('button', { name: /Actions/ }));
    await user.click(await screen.findByRole('menuitem', { name: 'Supprimer' }));
    const confirm = await screen.findByRole('dialog', { name: /Supprimer la promotion/ });
    await user.click(within(confirm).getByRole('button', { name: 'Supprimer' }));
    await waitFor(() => expect(api.find(`DELETE ${B}/promotions/PR1`)).toHaveLength(1));
    await user.click(screen.getByRole('switch', { name: 'Corbeille' }));
    await waitFor(() =>
      expect(api.calls.some((c) => c.query.get('deleted') === 'true')).toBe(true),
    );
    await user.click(await screen.findByRole('button', { name: /Actions/ }));
    await user.click(await screen.findByRole('menuitem', { name: 'Restaurer' }));
    const restore = await screen.findByRole('dialog', { name: /Restaurer la promotion/ });
    await user.click(within(restore).getByRole('button', { name: 'Restaurer' }));
    await waitFor(() => expect(api.find(`POST ${B}/promotions/PR1/restore`)).toHaveLength(1));
  });
});
