import { describe, expect, it } from 'vitest';
import { mockApi, problem } from '../test/app';
import { expectRequests } from '../test/endpoints';
import { ApiError } from './client';
import * as api from './inventory';
import * as ops from './inventoryOps';

const B = '/v1/inventory';

describe('inventory api', () => {
  it('calls the item endpoints', () => {
    const input = { kind: 'tool', name: 'Perceuse', site_id: 'paris' } as const;
    const filters = { q: 'perc', site: 'paris', kind: 'tool', cursor: 'c1' } as const;
    return expectRequests([
      [
        () => api.listItems({ ...filters, limit: 25 }),
        `GET ${B}/items`,
        undefined,
        { ...filters, limit: '25' },
      ],
      [() => api.getItem('i1'), `GET ${B}/items/i1`],
      [() => api.createItem(input), `POST ${B}/items`, input],
      [
        () => api.updateItem('i1', { name: 'X', version: 2 }),
        `PATCH ${B}/items/i1`,
        { name: 'X', version: 2 },
      ],
      [() => api.deleteItem('i1'), `DELETE ${B}/items/i1`],
      [() => api.deleteItem('i1', true), `DELETE ${B}/items/i1`, undefined, { force: 'true' }],
      [() => api.restoreItem('i1'), `POST ${B}/items/i1/restore`],
      [() => api.setItemStatus('i1', 'lost', ''), `PUT ${B}/items/i1/status`, { status: 'lost' }],
      [
        () => api.moveItem('i1', 'paris', ''),
        `POST ${B}/items/i1/move`,
        { site_id: 'paris', location_id: '' },
      ],
      [
        () => api.bulkItems({ ids: ['i1'], action: 'delete' }),
        `POST ${B}/items/bulk`,
        { ids: ['i1'], action: 'delete' },
      ],
      [
        () => api.itemHistory('i1', { cursor: 'c' }),
        `GET ${B}/items/i1/history`,
        undefined,
        { cursor: 'c' },
      ],
      [() => api.listMovements('i1', {}), `GET ${B}/items/i1/movements`],
      [
        () => api.addMovement('i1', { type: 'out', quantity: 2 }),
        `POST ${B}/items/i1/movements`,
        { type: 'out', quantity: 2 },
      ],
      [() => api.printLabel('i1', 3), `POST ${B}/items/i1/print-label`, { copies: 3 }],
      [() => api.resolveCode('A-1'), `GET ${B}/resolve/A-1`],
      [() => api.getSiteSettings('paris'), `GET ${B}/sites/paris/settings`],
      [
        () => api.putSiteSettings('paris', true),
        `PUT ${B}/sites/paris/settings`,
        { low_stock_alerts: true },
      ],
    ]);
  });

  it('calls the location, maintenance and issue endpoints', () => {
    const location = { site_id: 'paris', type: 'room', name: 'A' };
    const type = { key: 'bin', name: 'Bac' };
    const plan = { item_id: 'i1', title: 'Graisser', every_days: 30 };
    const issue = { item_id: 'i1', title: 'Cassé' };
    return expectRequests([
      [
        () => ops.listLocations({ site: 'paris', parent: 'root', limit: 200 }),
        `GET ${B}/locations`,
        undefined,
        { site: 'paris', parent: 'root', limit: '200' },
      ],
      [() => ops.getLocation('l1'), `GET ${B}/locations/l1`],
      [() => ops.createLocation(location), `POST ${B}/locations`, location],
      [() => ops.updateLocation('l1', { name: 'B' }), `PATCH ${B}/locations/l1`, { name: 'B' }],
      [() => ops.deleteLocation('l1'), `DELETE ${B}/locations/l1`],
      [() => ops.moveLocation('l1', ''), `POST ${B}/locations/l1/move`, { parent_id: '' }],
      [() => ops.listLocationTypes('paris'), `GET ${B}/sites/paris/location-types`],
      [() => ops.createLocationType('paris', type), `POST ${B}/sites/paris/location-types`, type],
      [() => ops.updateLocationType('t1', type), `PATCH ${B}/location-types/t1`, type],
      [() => ops.deleteLocationType('t1'), `DELETE ${B}/location-types/t1`],
      [
        () => ops.listPlans({ item: 'i1' }),
        `GET ${B}/maintenance/plans`,
        undefined,
        { item: 'i1' },
      ],
      [() => ops.createPlan(plan), `POST ${B}/maintenance/plans`, plan],
      [
        () => ops.updatePlan('p1', { active: false }),
        `PATCH ${B}/maintenance/plans/p1`,
        { active: false },
      ],
      [() => ops.deletePlan('p1'), `DELETE ${B}/maintenance/plans/p1`],
      [
        () => ops.completeTask('t1', 'ok'),
        `POST ${B}/maintenance/tasks/t1/complete`,
        { notes: 'ok' },
      ],
      [
        () => ops.listIssues({ item: 'i1', status: 'open' }),
        `GET ${B}/issues`,
        undefined,
        { item: 'i1', status: 'open' },
      ],
      [() => ops.reportIssue(issue), `POST ${B}/issues`, issue],
      [
        () => ops.updateIssue('is1', { assignee_id: 'kc-1' }),
        `PATCH ${B}/issues/is1`,
        { assignee_id: 'kc-1' },
      ],
      [
        () => ops.setIssueStatus('is1', 'resolved', 'changé'),
        `PUT ${B}/issues/is1/status`,
        { status: 'resolved', resolution: 'changé' },
      ],
    ]);
  });

  it('downloads labels, exports and imports CSV datasets, resolving 422 with the errors', async () => {
    const report = { dry_run: true, valid: 0, errors: [{ line: 2, message: 'required' }] };
    const m = mockApi({
      [`GET ${B}/items/i1/label.svg`]: () => new Response('<svg/>'),
      [`GET ${B}/consumables/export.csv`]: () => new Response('a'),
      [`POST ${B}/locations/import`]: () => problem(422, 'invalid', report),
      [`POST ${B}/items/import`]: () => problem(403, 'forbidden'),
    });
    expect((await api.itemLabel('i1')).filename).toBe('label.svg');
    await api.exportInventoryCsv('consumables', { site: 'paris' });
    expect(m.calls[1]?.query.get('site')).toBe('paris');
    const file = new File(['x'], 'l.csv');
    expect((await api.importInventoryCsv('locations', file, true)).errors).toHaveLength(1);
    expect(m.calls[2]?.query.get('dry_run')).toBe('true');
    expect(m.calls[2]?.body).toBeInstanceOf(FormData);
    await expect(api.importInventoryCsv('items', file, false)).rejects.toThrow(ApiError);
  });
});
