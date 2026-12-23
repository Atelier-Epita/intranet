import { uploadFile } from '../../api/files';
import { createOrder, orderArn, updateOrder } from '../../api/sales';
import type { Order } from '../../api/salesTypes';
import { depthFirst } from '../lines/lineOrder';
import { type FileValue, filesOf } from '../lines/personalization';
import { type OrderValues, orderInput } from './orderForm';
import { isComponent } from './orderLines';

/** A file picked in the form could not be sent; what was saved before it is kept. */
export class FileUploadError extends Error {
  readonly fileName: string;

  constructor(fileName: string, cause: unknown) {
    super(`upload of ${fileName} failed`, { cause });
    this.name = 'FileUploadError';
    this.fileName = fileName;
  }
}

/** What a form already stored: kept between two attempts, so that nothing is created twice. */
export interface OrderDraft {
  order?: Order;
  /** Line IDs by form key. */
  lines: Map<string, string>;
  /** Stored file IDs by local file ID. */
  files: Map<string, string>;
}

export const newDraft = (order?: Order): OrderDraft => ({
  order,
  lines: new Map(),
  files: new Map(),
});

export interface SaveOrderOptions {
  amend: boolean;
  draft: OrderDraft;
  /** The order now exists, its files not yet. */
  onCreated?: (order: Order) => void;
  onProgress?: (sent: number, total: number) => void;
}

function inputOf(values: OrderValues, { amend, draft }: SaveOrderOptions) {
  const { input } = orderInput(values, { amend, saved: draft });
  if (!input) throw new Error('the order form was not validated');
  return input;
}

/** Links the form lines to the ones just created: both are depth first. */
function rememberLines(values: OrderValues, order: Order, draft: OrderDraft) {
  const stored = order.lines.filter((l) => !isComponent(l));
  depthFirst(values.lines).forEach((line, i) => {
    const id = stored[i]?.id;
    if (id) draft.lines.set(line.key, id);
  });
}

/**
 * Saves an order and its new files. Files belong to a saved order: a new one is first created
 * without them, then updated with their references. Calling it again after a failure goes on from
 * where it stopped.
 */
export async function saveOrder(values: OrderValues, options: SaveOrderOptions): Promise<Order> {
  const { draft, onCreated, onProgress } = options;
  const files = filesOf(values.lines).filter((f): f is FileValue & { file: File } =>
    Boolean(f.file),
  );
  let order = draft.order;
  if (!order) {
    order = await createOrder(inputOf(values, options));
    draft.order = order;
    rememberLines(values, order, draft);
    if (files.length === 0) return order;
    onCreated?.(order);
  }
  const waiting = files.filter((f) => !draft.files.has(f.id));
  for (const [i, { id, name, file }] of waiting.entries()) {
    onProgress?.(i + 1, waiting.length);
    try {
      const stored = await uploadFile(file, { owner: orderArn(order) }, name);
      draft.files.set(id, stored.id);
    } catch (cause) {
      throw new FileUploadError(name, cause);
    }
  }
  return updateOrder(order.id, inputOf(values, options));
}
