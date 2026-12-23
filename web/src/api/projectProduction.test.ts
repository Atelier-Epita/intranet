import { it } from 'vitest';
import { expectRequests } from '../test/endpoints';
import * as api from './projectProduction';

const B = '/v1/projects';
const P = `${B}/p1/production`;

it('calls the production endpoints of a project', () => {
  const status = { item_ids: ['i1'], status: 'waiting' as const, include_options: true };
  const print = { template: 'checklist', copies: 1 };
  const design = { asset_id: 'a1', scope: 'order' } as const;
  return expectRequests([
    [() => api.getProduction('p1'), `GET ${P}`],
    [() => api.syncProduction('p1'), `POST ${P}/sync`],
    [
      () => api.listItems('p1', { line: 'l1', kind: 'option', roots: true, limit: 5 }),
      `GET ${P}/items`,
      undefined,
      { line: 'l1', kind: 'option', roots: 'true', limit: '5' },
    ],
    [() => api.setItemsStatus('p1', status), `POST ${P}/status`, status],
    [
      () => api.createItemGroup('p1', 'Box', ['i1']),
      `POST ${P}/groups`,
      { name: 'Box', item_ids: ['i1'] },
    ],
    [() => api.printItemLabels('p1', print), `POST ${P}/labels`, print],
    [
      () => api.listProductionTasks('p1', { limit: 5 }),
      `GET ${P}/tasks`,
      undefined,
      { limit: '5' },
    ],
    [() => api.listDesigns('p1'), `GET ${P}/designs`],
    [() => api.attachDesigns('p1', design), `POST ${P}/designs`, design],
    [
      () => api.rescopeDesign('p1', 'd1', { scope: 'order' }),
      `PATCH ${P}/designs/d1`,
      { scope: 'order' },
    ],
    [() => api.deleteDesign('p1', 'd1'), `DELETE ${P}/designs/d1`],
  ]);
});

it('calls the item and task endpoints', () =>
  expectRequests([
    [() => api.getItem('i1'), `GET ${B}/items/i1`],
    [() => api.getItemByCode('P-1'), `GET ${B}/items/by-code/P-1`],
    [() => api.updateItem('i1', { notes: 'x' }), `PATCH ${B}/items/i1`, { notes: 'x' }],
    [
      () => api.itemLabel('i1', 'checklist'),
      `GET ${B}/items/i1/label.svg`,
      undefined,
      { template: 'checklist' },
    ],
    [() => api.listItemHistory('i1'), `GET ${B}/items/i1/history`],
    [
      () => api.reportItemFailure('i1', { reason: 'x' }),
      `POST ${B}/items/i1/failure`,
      { reason: 'x' },
    ],
    [() => api.ungroupItem('i1'), `POST ${B}/items/i1/ungroup`],
    [() => api.addItemTask('i1', { name: 'x' }), `POST ${B}/items/i1/tasks`, { name: 'x' }],
    [
      () => api.setTaskStatus('t1', 'done'),
      `POST ${B}/tasks/t1/status`,
      { status: 'done', cascade: false },
    ],
    [() => api.updateTask('t1', { text: 'x' }), `PATCH ${B}/tasks/t1`, { text: 'x' }],
  ]));
