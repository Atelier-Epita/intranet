import type { Sheet } from '../api/borrowingTypes';
import { mockApi } from './app';

const B = '/v1/borrowing';

export const files = {
  'GET /v1/files/f1/url': { url: 'https://s3/f1', variant: 'thumb', expires_at: '' },
  'GET /v1/files/sig/url': { url: 'https://s3/sig', variant: 'thumb', expires_at: '' },
  'GET /v1/files/r1/url': { url: 'https://s3/r1', variant: 'thumb', expires_at: '' },
};

export const detection = {
  codes: [{ image_index: 0, text: 'x', format: 'qr' }],
  suggestions: [
    {
      code: 'B',
      image_index: 0,
      item_id: 'i2',
      name: 'Scie',
      status: 'available',
      available: true,
      on_sheet: false,
      returned: false,
    },
    {
      code: 'A',
      image_index: 0,
      item_id: 'i1',
      name: 'Perceuse',
      status: 'available',
      available: true,
      on_sheet: true,
      returned: false,
    },
  ],
  unresolved: ['ZZ-0000'],
};

/** Stateful sheet store: PATCH applies the patch, actions set the status. */
export function sheetApi(initial: Sheet, extra: Record<string, unknown> = {}) {
  let current = initial;
  const set = (next: Partial<Sheet>) => {
    current = { ...current, ...next, version: current.version + 1 };
    return current;
  };
  return mockApi({
    ...files,
    [`GET ${B}/sheets/s1`]: () => current,
    [`PATCH ${B}/sheets/s1`]: (c: {
      body: { item_ids?: string[]; checkout_photo_ids?: string[] };
    }) =>
      set({
        ...(c.body.checkout_photo_ids ? { checkout_photo_ids: c.body.checkout_photo_ids } : {}),
        ...(c.body.item_ids
          ? {
              lines: c.body.item_ids.map((id) => ({
                item_id: id,
                name: id === 'i1' ? 'Perceuse' : 'Scie',
              })),
            }
          : {}),
      }),
    'POST /v1/files': (c: { body: FormData }) => ({
      id: c.body.get('purpose') === 'signature' ? 'sig' : 'f1',
    }),
    [`POST ${B}/sheets/s1/detect-items`]: detection,
    [`POST ${B}/sheets/s1/submit`]: () =>
      set({
        status: 'pending_approval',
        submitted_at: '2026-10-07T09:00:00Z',
        signature: { file_id: 'sig', signer_name: 'Ada', signed_at: '' },
      }),
    [`POST ${B}/sheets/s1/approve`]: () =>
      set({ status: 'checked_out', approved_at: '2026-10-07T09:30:00Z' }),
    [`POST ${B}/sheets/s1/cancel`]: () =>
      set({ status: 'cancelled', cancelled_at: '2026-10-07T10:00:00Z' }),
    ...extra,
  });
}
