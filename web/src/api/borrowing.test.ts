import { afterEach, describe, expect, it, vi } from 'vitest';
import { mockApi, noContent, page } from '../test/app';
import * as api from './borrowing';
import * as files from './files';

afterEach(() => {
  vi.unstubAllGlobals();
});

const B = '/v1/borrowing';

describe('borrowing api', () => {
  it('builds the sheet ARN', () => {
    expect(api.sheetArn({ id: 's1', site_id: 'paris' })).toBe('atl:borrowing:paris:sheet/s1');
  });

  it('sends sheet calls with the right method, path and body', async () => {
    const m = mockApi({
      [`GET ${B}/sheets`]: page([]),
      [`GET ${B}/sheets/s1`]: {},
      [`POST ${B}/sheets`]: {},
      [`PATCH ${B}/sheets/s1`]: {},
      [`POST ${B}/sheets/s1/submit`]: {},
      [`GET ${B}/sheets/s1/signing`]: {
        token: 't',
        signing_url: 'https://sign.test/sign/t',
        qr: '',
      },
      [`POST ${B}/sheets/s1/signing/refresh`]: {},
      [`DELETE ${B}/sheets/s1/signing`]: {},
      [`POST ${B}/sheets/s1/approve`]: {},
      [`POST ${B}/sheets/s1/cancel`]: {},
      [`POST ${B}/sheets/s1/returns`]: {},
      [`POST ${B}/sheets/s1/detect-items`]: { codes: [], suggestions: [], unresolved: [] },
      [`GET ${B}/sheets/export.csv`]: () => new Response('id'),
    });
    await api.listSheets({ mine: true, overdue: true, limit: 25 });
    await api.getSheet('s1');
    await api.createSheet({
      site_id: 'paris',
      borrower: { kind: 'member', member_id: 'kc-1' },
      item_ids: ['i1'],
      due_at: '2026-10-10T16:00:00Z',
    });
    await api.updateSheet('s1', { checkout_photo_ids: ['f1'] });
    await api.submitSheet('s1');
    await api.getSigning('s1');
    await api.refreshSigning('s1');
    await api.withdrawSigning('s1');
    await api.approveSheet('s1');
    await api.cancelSheet('s1');
    await api.returnItems('s1', { item_ids: ['i1'] });
    await api.detectItems('s1', ['f1']);
    await api.exportSheetsCsv({ status: 'checked_out' });
    expect(Object.fromEntries(m.calls[0]?.query ?? [])).toEqual({
      mine: 'true',
      overdue: 'true',
      limit: '25',
    });
    expect(m.find(`POST ${B}/sheets/s1/submit`)).toHaveLength(1);
    expect(m.find(`GET ${B}/sheets/s1/signing`)).toHaveLength(1);
    expect(m.find(`POST ${B}/sheets/s1/signing/refresh`)).toHaveLength(1);
    expect(m.find(`DELETE ${B}/sheets/s1/signing`)).toHaveLength(1);
    expect(m.find(`POST ${B}/sheets/s1/detect-items`)[0]?.body).toEqual({ file_ids: ['f1'] });
    expect(m.find(`GET ${B}/sheets/export.csv`)[0]?.query.get('status')).toBe('checked_out');
  });

  it('handles persons and identity documents without caching', async () => {
    const m = mockApi({
      [`POST ${B}/identity/extract`]: { first_name: 'A' },
      [`GET ${B}/persons`]: page([]),
      [`GET ${B}/persons/p1`]: {},
      [`POST ${B}/persons`]: {},
      [`PATCH ${B}/persons/p1`]: {},
      [`PUT ${B}/persons/p1/photo`]: {},
      [`GET ${B}/persons/p1/identity`]: {},
      [`GET ${B}/persons/p1/photo`]: () =>
        new Response('x', { headers: { 'Content-Type': 'image/webp' } }),
    });
    const photo = new Blob(['img'], { type: 'image/jpeg' });
    await api.extractIdentity(photo);
    await api.listPersons({ q: 'dup', status: 'active' });
    await api.getPerson('p1');
    const input = {
      first_name: 'Jean',
      last_name: 'Dupont',
      birth_date: '2000-01-02',
      document_type: 'fr_id_card' as const,
      site_id: 'paris',
      email: '',
    };
    await api.createPerson(input);
    await api.createPerson(input, new File(['x'], 'id.jpg'));
    await api.updatePerson('p1', { phone: '' });
    await api.replacePersonPhoto('p1', photo);
    await api.getPersonIdentity('p1');
    const blob = await api.getPersonPhoto('p1');
    expect(blob.size).toBe(1);
    const extract = m.calls[0]?.body as FormData;
    expect(extract.get('kind')).toBe('auto');
    expect(m.calls[3]?.body).toEqual(input);
    const multipart = m.calls[4]?.body as FormData;
    expect(multipart.get('first_name')).toBe('Jean');
    expect(multipart.has('email')).toBe(false);
    expect(multipart.get('photo')).toBeInstanceOf(File);
    const init = m.fn.mock.calls.at(-1)?.[1] as RequestInit;
    expect(init.cache).toBe('no-store');
  });
});

describe('files api', () => {
  it('uploads with owner, parents and purpose, lists, deletes and signs URLs', async () => {
    const m = mockApi({
      'POST /v1/files': { id: 'f1' },
      'GET /v1/files': page([]),
      'DELETE /v1/files/f1': noContent(),
      'GET /v1/files/f1/url': { url: 'https://s3/x', variant: 'thumb' },
    });
    await files.uploadFile(new Blob(['x']), {
      owner: 'atl:inventory:paris:item/i1',
      parents: ['atl:projects:paris:project/p1'],
      purpose: 'photo',
    });
    await files.uploadFile(new File(['x'], 'a.png'), { owner: 'o' });
    await files.listFiles('o', { limit: 5 });
    await files.deleteFile('f1');
    const url = await files.fileUrl('f1', 'thumb');
    expect(url.url).toBe('https://s3/x');
    const form = m.calls[0]?.body as FormData;
    expect(form.get('owner')).toBe('atl:inventory:paris:item/i1');
    expect(form.getAll('parents')).toEqual(['atl:projects:paris:project/p1']);
    expect(form.get('purpose')).toBe('photo');
    expect((m.calls[1]?.body as FormData | undefined)?.has('purpose')).toBe(false);
    expect(m.calls[2]?.query.get('owner')).toBe('o');
    expect(m.calls[4]?.query.get('variant')).toBe('thumb');
  });
});
