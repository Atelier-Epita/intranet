import { afterEach, describe, expect, it, vi } from 'vitest';
import { mockApi, noContent, page, problem } from '../test/app';
import * as api from './sales';

afterEach(() => {
  vi.unstubAllGlobals();
});

const B = '/v1/sales';

describe('sales api', () => {
  it('lists products and categories with filters', async () => {
    const m = mockApi({
      [`GET ${B}/products`]: page([]),
      [`GET ${B}/categories`]: page([]),
    });
    await api.listProducts({ q: 'mug', kind: 'good', active: 'true', deleted: true, limit: 25 });
    await api.listCategories({ deleted: undefined, cursor: 'c1' });
    expect(Object.fromEntries(m.calls[0]?.query ?? [])).toEqual({
      q: 'mug',
      kind: 'good',
      active: 'true',
      deleted: 'true',
      limit: '25',
    });
    expect(Object.fromEntries(m.calls[1]?.query ?? [])).toEqual({ cursor: 'c1' });
  });

  it('sends writes with the right method and path', async () => {
    const m = mockApi({
      [`GET ${B}/products/P1`]: { id: 'P1' },
      [`POST ${B}/products`]: { id: 'P1' },
      [`PUT ${B}/products/P1`]: { id: 'P1' },
      [`DELETE ${B}/products/P1`]: noContent(),
      [`POST ${B}/products/P1/restore`]: { id: 'P1' },
      [`POST ${B}/products/bulk`]: { results: [{ id: 'P1', ok: true }] },
      [`GET ${B}/categories/C1`]: { id: 'C1' },
      [`POST ${B}/categories`]: { id: 'C1' },
      [`PUT ${B}/categories/C1`]: { id: 'C1' },
      [`DELETE ${B}/categories/C1`]: noContent(),
      [`POST ${B}/categories/C1/restore`]: { id: 'C1' },
      [`GET ${B}/products/P1/assets`]: page([]),
      [`POST ${B}/products/P1/assets`]: { id: 'A1' },
      [`PATCH ${B}/products/P1/assets/A1`]: { id: 'A1' },
      [`DELETE ${B}/products/P1/assets/A1`]: noContent(),
    });
    const input = {} as Parameters<typeof api.createProduct>[0];
    await api.getProduct('P1');
    await api.createProduct(input);
    await api.updateProduct('P1', input);
    await api.deleteProduct('P1');
    await api.restoreProduct('P1');
    expect(await api.bulkProducts({ ids: ['P1'], action: 'activate' })).toEqual([
      { id: 'P1', ok: true },
    ]);
    const cat = { name: 'X', description: '', attributes: [] };
    await api.getCategory('C1');
    await api.createCategory(cat);
    await api.updateCategory('C1', cat);
    await api.deleteCategory('C1');
    await api.restoreCategory('C1');
    const asset = { name: 'a', role: 'design' as const, scope: 'order' as const, notes: '' };
    await api.listAssets('P1');
    await api.createAsset('P1', { ...asset, file_id: 'F1' });
    await api.updateAsset('P1', 'A1', asset);
    await api.deleteAsset('P1', 'A1');
    expect(m.calls.map((c) => `${c.method} ${c.path}`)).toEqual([
      `GET ${B}/products/P1`,
      `POST ${B}/products`,
      `PUT ${B}/products/P1`,
      `DELETE ${B}/products/P1`,
      `POST ${B}/products/P1/restore`,
      `POST ${B}/products/bulk`,
      `GET ${B}/categories/C1`,
      `POST ${B}/categories`,
      `PUT ${B}/categories/C1`,
      `DELETE ${B}/categories/C1`,
      `POST ${B}/categories/C1/restore`,
      `GET ${B}/products/P1/assets`,
      `POST ${B}/products/P1/assets`,
      `PATCH ${B}/products/P1/assets/A1`,
      `DELETE ${B}/products/P1/assets/A1`,
    ]);
    expect(m.calls[5]?.body).toEqual({ ids: ['P1'], action: 'activate' });
  });

  it('imports CSV and resolves validation reports', async () => {
    const report = { dry_run: true, valid: 0, errors: [{ line: 2, message: 'required' }] };
    const m = mockApi({
      [`POST ${B}/products/import`]: (c: { query: URLSearchParams }) =>
        c.query.get('dry_run')
          ? new Response(JSON.stringify(report), {
              status: 422,
              headers: { 'Content-Type': 'application/json' },
            })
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
    const file = await api.exportProducts();
    expect(file.filename).toBe('produits.csv');
    expect(api.productArn('P1')).toBe('atl:sales:*:product/P1');
  });
});
