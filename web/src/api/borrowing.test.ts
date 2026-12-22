import { describe, expect, it } from 'vitest';
import { mockApi, noContent, page } from '../test/app';
import { expectRequests } from '../test/endpoints';
import * as api from './borrowing';
import * as files from './files';

const B = '/v1/borrowing';

describe('borrowing api', () => {
  it('builds the sheet ARN', () => {
    expect(api.sheetArn({ id: 's1', site_id: 'paris' })).toBe('atl:borrowing:paris:sheet/s1');
  });

  it('calls the sheet endpoints', () => {
    const sheet = {
      site_id: 'paris',
      borrower: { kind: 'member' as const, member_id: 'kc-1' },
      item_ids: ['i1'],
      due_at: '2026-10-10T16:00:00Z',
    };
    const S1 = `${B}/sheets/s1`;
    return expectRequests([
      [
        () => api.listSheets({ mine: true, overdue: true, limit: 25 }),
        `GET ${B}/sheets`,
        undefined,
        { mine: 'true', overdue: 'true', limit: '25' },
      ],
      [() => api.getSheet('s1'), `GET ${S1}`],
      [() => api.createSheet(sheet), `POST ${B}/sheets`, sheet],
      [
        () => api.updateSheet('s1', { checkout_photo_ids: ['f1'] }),
        `PATCH ${S1}`,
        { checkout_photo_ids: ['f1'] },
      ],
      [() => api.submitSheet('s1'), `POST ${S1}/submit`],
      [() => api.getSigning('s1'), `GET ${S1}/signing`],
      [() => api.refreshSigning('s1'), `POST ${S1}/signing/refresh`],
      [() => api.withdrawSigning('s1'), `DELETE ${S1}/signing`],
      [() => api.approveSheet('s1'), `POST ${S1}/approve`],
      [() => api.cancelSheet('s1'), `POST ${S1}/cancel`],
      [
        () => api.returnItems('s1', { item_ids: ['i1'] }),
        `POST ${S1}/returns`,
        { item_ids: ['i1'] },
      ],
      [() => api.detectItems('s1', ['f1']), `POST ${S1}/detect-items`, { file_ids: ['f1'] }],
      [
        () => api.exportSheetsCsv({ status: 'checked_out' }),
        `GET ${B}/sheets/export.csv`,
        undefined,
        { status: 'checked_out' },
      ],
    ]);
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
      [`GET ${B}/persons/p1/photo`]: () => new Response('x'),
    });
    const photo = new Blob(['img'], { type: 'image/jpeg' });
    const input = {
      first_name: 'Jean',
      last_name: 'Dupont',
      birth_date: '2000-01-02',
      document_type: 'fr_id_card' as const,
      site_id: 'paris',
      email: '',
    };
    await api.extractIdentity(photo);
    await api.listPersons({ q: 'dup', status: 'active' });
    await api.getPerson('p1');
    await api.createPerson(input);
    await api.createPerson(input, new File(['x'], 'id.jpg'));
    await api.updatePerson('p1', { phone: '' });
    await api.replacePersonPhoto('p1', photo);
    await api.getPersonIdentity('p1');
    expect((await api.getPersonPhoto('p1')).size).toBe(1);
    const extraction = m.calls[0]?.body as FormData;
    expect(extraction.get('kind')).toBe('auto');
    expect(m.calls[3]?.body).toEqual(input);
    const multipart = m.calls[4]?.body as FormData;
    expect(multipart.get('first_name')).toBe('Jean');
    expect(multipart.has('email')).toBe(false);
    expect(multipart.get('photo')).toBeInstanceOf(File);
    const uncached = m.calls.filter((_, i) => m.fn.mock.calls[i]?.[1]?.cache === 'no-store');
    expect(uncached.map((c) => c.path)).toEqual([
      `${B}/identity/extract`,
      `${B}/persons/p1/identity`,
      `${B}/persons/p1/photo`,
    ]);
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
    expect((await files.fileUrl('f1', 'thumb')).url).toBe('https://s3/x');
    const form = m.calls[0]?.body as FormData;
    expect(form.get('owner')).toBe('atl:inventory:paris:item/i1');
    expect(form.getAll('parents')).toEqual(['atl:projects:paris:project/p1']);
    expect(form.get('purpose')).toBe('photo');
    const other = m.calls[1]?.body as FormData;
    expect(other.has('purpose')).toBe(false);
    expect(m.calls[2]?.query.get('owner')).toBe('o');
    expect(m.calls[4]?.query.get('variant')).toBe('thumb');
  });
});
