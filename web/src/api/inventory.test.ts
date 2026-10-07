import { afterEach, describe, expect, it, vi } from 'vitest';
import { mockApi, noContent, page, problem } from '../test/app';
import { ApiError } from './client';
import * as api from './inventory';
import * as ops from './inventoryOps';

afterEach(() => {
  vi.unstubAllGlobals();
});

const B = '/v1/inventory';

function route(calls: { method: string; path: string }[]) {
  return calls.map((c) => `${c.method} ${c.path}`);
}

describe('inventory api', () => {
  it('lists items with filters and pagination', async () => {
    const m = mockApi({ [`GET ${B}/items`]: page([]) });
    await api.listItems({ q: 'perc', site: 'paris', kind: 'tool', limit: 25, cursor: 'c1' });
    expect(Object.fromEntries(m.calls[0]?.query ?? [])).toEqual({
      q: 'perc',
      site: 'paris',
      kind: 'tool',
      limit: '25',
      cursor: 'c1',
    });
  });

  it('sends item writes with the right method, path and body', async () => {
    const m = mockApi({
      [`GET ${B}/items/i1`]: { id: 'i1' },
      [`POST ${B}/items`]: { id: 'i1' },
      [`PATCH ${B}/items/i1`]: {},
      [`DELETE ${B}/items/i1`]: (c: { query: URLSearchParams }) =>
        c.query.get('force') ? noContent() : { id: 'i1' },
      [`POST ${B}/items/i1/restore`]: {},
      [`PUT ${B}/items/i1/status`]: {},
      [`POST ${B}/items/i1/move`]: {},
      [`POST ${B}/items/bulk`]: { results: [] },
      [`GET ${B}/items/i1/history`]: page([]),
      [`GET ${B}/items/i1/movements`]: page([]),
      [`POST ${B}/items/i1/movements`]: {},
      [`POST ${B}/items/i1/print-label`]: {},
      [`GET ${B}/resolve/A-1`]: { id: 'i1' },
      [`GET ${B}/sites/paris/settings`]: {},
      [`PUT ${B}/sites/paris/settings`]: {},
      [`GET ${B}/items/i1/label.svg`]: () => new Response('<svg/>'),
    });
    await api.getItem('i1');
    await api.createItem({ kind: 'tool', name: 'Perceuse', site_id: 'paris' });
    await api.updateItem('i1', { name: 'X', version: 2 });
    await api.deleteItem('i1');
    expect(await api.deleteItem('i1', true)).toBeUndefined();
    await api.restoreItem('i1');
    await api.setItemStatus('i1', 'perdu', '');
    await api.moveItem('i1', 'paris', '');
    await api.bulkItems({ ids: ['i1'], action: 'delete' });
    await api.itemHistory('i1', { cursor: 'c' });
    await api.listMovements('i1', {});
    await api.addMovement('i1', { type: 'out', quantity: 2 });
    await api.printLabel('i1', 3);
    await api.resolveCode('A-1');
    await api.getSiteSettings('paris');
    await api.putSiteSettings('paris', true);
    const label = await api.itemLabel('i1');
    expect(label.filename).toBe('etiquette.svg');
    expect(m.find(`PUT ${B}/items/i1/status`)[0]?.body).toEqual({ status: 'perdu' });
    expect(m.find(`POST ${B}/items/i1/move`)[0]?.body).toEqual({
      site_id: 'paris',
      location_id: '',
    });
    expect(m.find(`POST ${B}/items/i1/print-label`)[0]?.body).toEqual({ copies: 3 });
    expect(m.find(`PUT ${B}/sites/paris/settings`)[0]?.body).toEqual({ low_stock_alerts: true });
    expect(m.find(`DELETE ${B}/items/i1`)[1]?.query.get('force')).toBe('true');
  });

  it('exports and imports CSV datasets, resolving 422 with the line errors', async () => {
    const report = { dry_run: true, valid: 0, errors: [{ line: 2, message: 'required' }] };
    const m = mockApi({
      [`GET ${B}/consumables/export.csv`]: () => new Response('a'),
      [`POST ${B}/locations/import`]: () =>
        new Response(JSON.stringify({ ...report, status: 422, title: 'x' }), { status: 422 }),
      [`POST ${B}/items/import`]: problem(403, 'forbidden'),
    });
    await api.exportInventoryCsv('consumables', { site: 'paris' });
    expect(m.calls[0]?.query.get('site')).toBe('paris');
    const res = await api.importInventoryCsv('locations', new File(['x'], 'l.csv'), true);
    expect(res.errors).toHaveLength(1);
    expect(m.calls[1]?.query.get('dry_run')).toBe('true');
    expect(m.calls[1]?.body).toBeInstanceOf(FormData);
    await expect(api.importInventoryCsv('items', new File(['x'], 'i.csv'), false)).rejects.toThrow(
      ApiError,
    );
  });

  it('manages locations, node types, maintenance and issues', async () => {
    const m = mockApi({
      [`GET ${B}/locations`]: page([]),
      [`GET ${B}/locations/l1`]: {},
      [`POST ${B}/locations`]: {},
      [`PATCH ${B}/locations/l1`]: {},
      [`DELETE ${B}/locations/l1`]: noContent(),
      [`POST ${B}/locations/l1/move`]: {},
      [`GET ${B}/sites/paris/location-types`]: page([]),
      [`POST ${B}/sites/paris/location-types`]: {},
      [`PATCH ${B}/location-types/t1`]: {},
      [`DELETE ${B}/location-types/t1`]: noContent(),
      [`GET ${B}/maintenance/plans`]: page([]),
      [`POST ${B}/maintenance/plans`]: {},
      [`PATCH ${B}/maintenance/plans/p1`]: {},
      [`DELETE ${B}/maintenance/plans/p1`]: noContent(),
      [`GET ${B}/maintenance/tasks`]: page([]),
      [`POST ${B}/maintenance/tasks/t1/complete`]: {},
      [`GET ${B}/issues`]: page([]),
      [`POST ${B}/issues`]: {},
      [`PATCH ${B}/issues/is1`]: {},
      [`PUT ${B}/issues/is1/status`]: {},
    });
    await ops.listLocations({ site: 'paris', parent: 'root', limit: 200 });
    await ops.getLocation('l1');
    await ops.createLocation({ site_id: 'paris', type: 'salle', name: 'A' });
    await ops.updateLocation('l1', { name: 'B' });
    await ops.deleteLocation('l1');
    await ops.moveLocation('l1', '');
    await ops.listLocationTypes('paris');
    await ops.createLocationType('paris', { key: 'bac', name: 'Bac' });
    await ops.updateLocationType('t1', { key: 'bac', name: 'Bac', order: 2 });
    await ops.deleteLocationType('t1');
    await ops.listPlans({ item: 'i1' });
    await ops.createPlan({ item_id: 'i1', title: 'Graisser', every_days: 30 });
    await ops.updatePlan('p1', { active: false });
    await ops.deletePlan('p1');
    await ops.listTasks({ item: 'i1' });
    await ops.completeTask('t1', 'ok');
    await ops.listIssues({ item: 'i1', status: 'ouvert' });
    await ops.reportIssue({ item_id: 'i1', title: 'Cassé' });
    await ops.updateIssue('is1', { assignee_id: 'kc-1' });
    await ops.setIssueStatus('is1', 'resolu', 'changé');
    expect(route(m.calls)).toHaveLength(20);
    expect(m.calls[0]?.query.get('parent')).toBe('root');
    expect(m.find(`POST ${B}/locations/l1/move`)[0]?.body).toEqual({ parent_id: '' });
    expect(m.find(`POST ${B}/maintenance/tasks/t1/complete`)[0]?.body).toEqual({ notes: 'ok' });
    expect(m.find(`PUT ${B}/issues/is1/status`)[0]?.body).toEqual({
      status: 'resolu',
      resolution: 'changé',
    });
  });
});
