import type { Article, Counts, Garment, Marking, OrderSummary, Task } from '../api/orderTypes';
import { PROJECT_ID } from './projectFixtures';

export const article: Article = {
  id: 'A1',
  label: 'Pull',
  color: 'Noir',
  sizes: ['S', 'M'],
  mockup_file_ids: ['F-mockup'],
  sheet_file_id: 'F-sheet',
  operations: [
    {
      id: 'O1',
      label: 'Logo dos',
      zone: 'back',
      technique: 'embroidery',
      minutes: 20,
      file_id: 'F-machine',
      notes: 'Fil blanc',
      personalised: false,
    },
    {
      id: 'O2',
      label: 'Quote',
      zone: 'heart',
      technique: 'flex',
      minutes: 80,
      personalised: true,
    },
  ],
};

export function counts(overrides: Partial<Counts> = {}): Counts {
  return {
    todo: 1,
    claimed: 1,
    done: 1,
    failed: 1,
    mine: 1,
    unprepared: 1,
    remaining_minutes: 80,
    ...overrides,
  };
}

export function summary(overrides: Partial<OrderSummary> = {}): OrderSummary {
  return {
    name: 'Sweats BDE',
    status: 'draft',
    articles: [article],
    operations: [{ project_id: PROJECT_ID, article_id: 'A1', operation_id: 'O1', ...counts() }],
    total: counts(),
    items: { finished: 2 },
    capabilities: { manage: true, produce: true },
    ...overrides,
  };
}

export function task(overrides: Partial<Task> = {}): Task {
  return {
    id: 'T1',
    item_id: 'I1',
    operation_id: 'O2',
    recipient: 'Ada',
    size: 'M',
    text: 'Salut',
    minutes: 80,
    status: 'todo',
    ...overrides,
  };
}

export function marking(overrides: Partial<Marking> = {}): Marking {
  const operation = article.operations[0] as Marking['operation'];
  return {
    ...task({ id: 'T1', operation_id: 'O1', text: undefined, minutes: 20 }),
    operation,
    ...overrides,
  };
}

export function garment(overrides: Partial<Garment> = {}): Garment {
  return {
    id: 'I1',
    project_id: PROJECT_ID,
    project_name: 'Sweats BDE',
    project_status: 'in_progress',
    article_id: 'A1',
    article: 'Pull',
    color: 'Noir',
    sheet_file_id: 'F-sheet',
    mockup_file_ids: ['F-mockup'],
    recipient: 'Ada',
    size: 'M',
    texts: { O2: 'Salut' },
    status: 'not_started',
    markings: [
      marking(),
      marking({
        id: 'T2',
        operation_id: 'O2',
        operation: article.operations[1] as Marking['operation'],
        text: 'Salut',
        minutes: 80,
      }),
    ],
    ...overrides,
  };
}
