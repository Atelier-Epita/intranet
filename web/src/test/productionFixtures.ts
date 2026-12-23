import type {
  LineCounts,
  ProductionItem,
  ProductionLine,
  ProjectProduction,
} from '../api/projectProductionTypes';
import { PROJECT_ID } from './projectFixtures';
import { productionItem } from './salesFixtures';

const ALL = { update: true, update_task: true, report_failure: true, print: true };

export const lineCounts = (o: Partial<LineCounts> = {}): LineCounts => ({
  total: 0,
  todo: 0,
  waiting: 0,
  in_progress: 0,
  done: 0,
  failed: 0,
  ...o,
});

/** A sold line of 20 mugs, half of them done. */
export function productionLine(o: Partial<ProductionLine> = {}): ProductionLine {
  return {
    line_id: 'L1',
    kind: 'item',
    product_id: 'P1',
    name: 'Mug',
    quantity: 20,
    producible: true,
    counts: lineCounts({ total: 20, todo: 9, waiting: 1, done: 10 }),
    ...o,
  };
}

/** Engraving sold with each mug. */
export function optionLine(o: Partial<ProductionLine> = {}): ProductionLine {
  return productionLine({
    line_id: 'L2',
    parent_line_id: 'L1',
    kind: 'option',
    name: 'Gravure',
    counts: lineCounts({ total: 20, todo: 20 }),
    ...o,
  });
}

/** Mug 1/20 of the first line. */
export function unit(o: Partial<ProductionItem> = {}): ProductionItem {
  return productionItem({
    id: 'U1',
    project_id: PROJECT_ID,
    line_id: 'L1',
    name: 'Mug',
    code: 'P-AAAA0001',
    index: 1,
    attributes: {},
    tasks: [],
    capabilities: ALL,
    ...o,
  });
}

/** Engraving to put on the mug 1/20. */
export function option(o: Partial<ProductionItem> = {}): ProductionItem {
  return unit({
    id: 'V1',
    line_id: 'L2',
    kind: 'option',
    name: 'Gravure',
    code: 'P-BBBB0001',
    host_id: 'U1',
    unit_id: 'U1',
    personalization: [{ key: 'quote', label: 'Citation', type: 'text', text: 'Bon café' }],
    ...o,
  });
}

/** Dashboard of a project producing 20 engraved mugs. */
export function production(o: Partial<ProjectProduction> = {}): ProjectProduction {
  return {
    order: {
      id: 'O1',
      number: 'C-PARIS-2026-0001',
      status: 'in_production',
      revision: 2,
      delivery_date: '2026-12-20',
    },
    synced_revision: 2,
    outdated: false,
    locked: false,
    late: false,
    progress: {
      items: 40,
      done: 10,
      percent: 25,
      units: 20,
      units_done: 0,
      tasks_total: 0,
      tasks: {},
      statuses: { todo: 29, waiting: 1, done: 10 },
    },
    lines: [productionLine(), optionLine()],
    workload: [],
    blocked: 0,
    activity: [],
    capabilities: ALL,
    ...o,
  };
}
