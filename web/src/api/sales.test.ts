import { describe, expect, it } from 'vitest';
import { mockApi, problem } from '../test/app';
import { expectRequests } from '../test/endpoints';
import { jsonResponse } from '../test/render';
import * as api from './sales';

const B = '/v1/sales';

describe('sales api', () => {
  it('calls the product, category and asset endpoints', () => {
    const product = { sku: 'P' } as unknown as Parameters<typeof api.createProduct>[0];
    const category = {
      name: 'X',
      description: '',
      attributes: [],
      parent_id: '',
      option_groups: [],
      fields: [],
      defaults: {},
    };
    const asset = { name: 'a', role: 'design' as const, scope: 'order' as const, notes: '' };
    return expectRequests([
      [
        () =>
          api.listProducts({ q: 'mug', kind: 'good', active: 'true', deleted: true, limit: 25 }),
        `GET ${B}/products`,
        undefined,
        { q: 'mug', kind: 'good', active: 'true', deleted: 'true', limit: '25' },
      ],
      [() => api.getProduct('P1'), `GET ${B}/products/P1`],
      [() => api.createProduct(product), `POST ${B}/products`, product],
      [() => api.updateProduct('P1', product), `PUT ${B}/products/P1`, product],
      [() => api.deleteProduct('P1'), `DELETE ${B}/products/P1`],
      [() => api.restoreProduct('P1'), `POST ${B}/products/P1/restore`],
      [
        () => api.bulkProducts({ ids: ['P1'], action: 'activate' }),
        `POST ${B}/products/bulk`,
        { ids: ['P1'], action: 'activate' },
      ],
      [
        () => api.listCategories({ deleted: undefined, cursor: 'c1' }),
        `GET ${B}/categories`,
        undefined,
        { cursor: 'c1' },
      ],
      [() => api.getCategory('C1'), `GET ${B}/categories/C1`],
      [() => api.createCategory(category), `POST ${B}/categories`, category],
      [() => api.updateCategory('C1', category), `PUT ${B}/categories/C1`, category],
      [() => api.deleteCategory('C1'), `DELETE ${B}/categories/C1`],
      [() => api.restoreCategory('C1'), `POST ${B}/categories/C1/restore`],
      [() => api.getEffectiveCategory('C1'), `GET ${B}/categories/C1/effective`],
      [() => api.getProductConfiguration('P1'), `GET ${B}/products/P1/configuration`],
      [
        () => api.arrangeCatalogue({ categories: [], products: [] }),
        `POST ${B}/catalogue/arrange`,
        { categories: [], products: [] },
      ],
      [() => api.getOrderPlan('O1'), `GET ${B}/orders/O1/plan`],
      [() => api.createOrderProject('O1'), `POST ${B}/orders/O1/project`, {}],
      [
        () => api.createOrderProject('O1', 'PS1'),
        `POST ${B}/orders/O1/project`,
        { preset_id: 'PS1' },
      ],
      [() => api.listAssets('P1'), `GET ${B}/products/P1/assets`],
      [
        () => api.createAsset('P1', { ...asset, file_id: 'F1' }),
        `POST ${B}/products/P1/assets`,
        { ...asset, file_id: 'F1' },
      ],
      [() => api.updateAsset('P1', 'A1', asset), `PATCH ${B}/products/P1/assets/A1`, asset],
      [() => api.deleteAsset('P1', 'A1'), `DELETE ${B}/products/P1/assets/A1`],
    ]);
  });

  it('calls the promotion and order endpoints', () => {
    const promotion = { name: 'R' } as unknown as Parameters<typeof api.createPromotion>[0];
    const order = { site_id: 's' } as unknown as Parameters<typeof api.createOrder>[0];
    const invoice = { mode: 'deposit', deposit_bp: 3000 } as const;
    const receipt = { received_quantity: 2, notes: 'ok', file_ids: [] };
    const orders = { site: 'paris', status: 'draft,confirmed', customer: 'C1', q: 'club' };
    return expectRequests([
      [
        () => api.listPromotions({ q: 'rent', active: 'true', deleted: true }),
        `GET ${B}/promotions`,
        undefined,
        { q: 'rent', active: 'true', deleted: 'true' },
      ],
      [() => api.getPromotion('PR1'), `GET ${B}/promotions/PR1`],
      [() => api.createPromotion(promotion), `POST ${B}/promotions`, promotion],
      [() => api.updatePromotion('PR1', promotion), `PUT ${B}/promotions/PR1`, promotion],
      [() => api.deletePromotion('PR1'), `DELETE ${B}/promotions/PR1`],
      [() => api.restorePromotion('PR1'), `POST ${B}/promotions/PR1/restore`],
      [() => api.listOrders(orders), `GET ${B}/orders`, undefined, orders],
      [() => api.getOrder('O1'), `GET ${B}/orders/O1`],
      [() => api.createOrder(order), `POST ${B}/orders`, order],
      [() => api.updateOrder('O1', order), `PUT ${B}/orders/O1`, order],
      [() => api.deleteOrder('O1'), `DELETE ${B}/orders/O1`],
      [
        () => api.changeOrderStatus('O1', 'confirmed'),
        `POST ${B}/orders/O1/status`,
        { status: 'confirmed' },
      ],
      [() => api.createOrderQuote('O1'), `POST ${B}/orders/O1/quote`],
      [() => api.createOrderInvoice('O1', invoice), `POST ${B}/orders/O1/invoices`, invoice],
      [
        () => api.receiveOrderLine('O1', 'L1', receipt),
        `POST ${B}/orders/O1/lines/L1/receipt`,
        receipt,
      ],
      [() => api.listOrderRevisions('O1'), `GET ${B}/orders/O1/revisions`],
    ]);
  });

  it('unwraps bulk results and order revisions', async () => {
    mockApi({
      [`POST ${B}/products/bulk`]: { results: [{ id: 'P1', ok: true }] },
      [`GET ${B}/orders/O1/revisions`]: { items: [{ id: 'R1' }] },
    });
    expect(await api.bulkProducts({ ids: ['P1'], action: 'activate' })).toEqual([
      { id: 'P1', ok: true },
    ]);
    expect(await api.listOrderRevisions('O1')).toEqual([{ id: 'R1' }]);
  });

  it('imports CSV and resolves validation reports', async () => {
    const report = { dry_run: true, valid: 0, errors: [{ line: 2, message: 'required' }] };
    const m = mockApi({
      [`POST ${B}/products/import`]: (c: { query: URLSearchParams }) =>
        c.query.get('dry_run')
          ? jsonResponse(report, { status: 422 })
          : problem(422, 'invalid_csv'),
    });
    expect(await api.importProducts(new File(['x'], 'p.csv'), true)).toMatchObject(report);
    expect(m.calls[0]?.body).toBeInstanceOf(FormData);
    await expect(api.importProducts(new File(['x'], 'p.csv'), false)).rejects.toThrow();
  });

  it('downloads the export and builds product ARNs', async () => {
    mockApi({
      [`GET ${B}/products/export.csv`]: new Response('sku;name\n', {
        headers: { 'Content-Disposition': 'attachment; filename="produits.csv"' },
      }),
    });
    expect((await api.exportProducts()).filename).toBe('produits.csv');
    expect(api.productArn('P1')).toBe('atl:sales:*:product/P1');
  });
});
