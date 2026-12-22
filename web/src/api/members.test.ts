import { describe, expect, it } from 'vitest';
import { mockApi, problem } from '../test/app';
import { expectRequests } from '../test/endpoints';
import { ApiError } from './client';
import * as api from './members';

const B = '/v1/members';

describe('members api', () => {
  it('calls the member endpoints', () => {
    const mandate = { position: 'Président', starts_on: '2026-01-01' };
    const page = { cursor: 'c' };
    return expectRequests([
      [
        () => api.listMembers({ q: 'gr', status: 'active', limit: 10, cursor: 'c1' }),
        `GET ${B}`,
        undefined,
        { q: 'gr', status: 'active', limit: '10', cursor: 'c1' },
      ],
      [() => api.getMember('m1'), `GET ${B}/m1`],
      [() => api.getMember('m1', true), `GET ${B}/m1`, undefined, { private: 'true' }],
      [() => api.getMyMember(), `GET ${B}/me`],
      [
        () => api.listDirectory({ q: 'gr', limit: 10 }),
        `GET ${B}/directory`,
        undefined,
        { q: 'gr', limit: '10' },
      ],
      [
        () => api.listDirectory({ ids: ['a', 'b'] }),
        `GET ${B}/directory`,
        undefined,
        { ids: 'a,b' },
      ],
      [
        () => api.createMember({ first_name: 'A', last_name: 'B' }),
        `POST ${B}`,
        { first_name: 'A', last_name: 'B' },
      ],
      [() => api.updateMember('m1', { pronouns: 'elle' }), `PATCH ${B}/m1`, { pronouns: 'elle' }],
      [() => api.setMemberStatus('m1', 'board'), `PUT ${B}/m1/status`, { status: 'board' }],
      [() => api.deleteMember('m1'), `DELETE ${B}/m1`],
      [() => api.deleteMember('m1', true), `DELETE ${B}/m1`, undefined, { force: 'true' }],
      [() => api.restoreMember('m1'), `POST ${B}/m1/restore`],
      [() => api.retryProvisioning('p1'), `POST ${B}/provisionings/p1/retry`],
      [
        () => api.bulkMembers({ ids: ['m1'], action: 'delete' }),
        `POST ${B}/bulk`,
        { ids: ['m1'], action: 'delete' },
      ],
      [() => api.listHistory('m1', page), `GET ${B}/m1/history`, undefined, page],
      [() => api.listTerms('m1', {}), `GET ${B}/m1/terms`],
      [() => api.listMandates('m1', {}), `GET ${B}/m1/mandates`],
      [() => api.createMandate('m1', mandate), `POST ${B}/m1/mandates`, mandate],
      [() => api.deleteMandate('m1', 'x1'), `DELETE ${B}/m1/mandates/x1`],
      [
        () => api.listMemberTrainings('m1', { limit: 5 }),
        `GET ${B}/m1/trainings`,
        undefined,
        { limit: '5' },
      ],
      [
        () => api.validateTraining('m1', 't1', '2026-01-01T00:00:00Z'),
        `POST ${B}/m1/trainings`,
        { training_id: 't1', validated_at: '2026-01-01T00:00:00Z' },
      ],
      [() => api.revokeTraining('m1', 'v1'), `DELETE ${B}/m1/trainings/v1`],
    ]);
  });

  it('calls the status and training type endpoints', () => {
    const status = { key: 'k', label: 'K', auto_renew: true, position: 0 };
    const type = { name: 'Laser', validity_days: 0 };
    return expectRequests([
      [() => api.listStatuses(), `GET ${B}/statuses`],
      [() => api.createStatus(status), `POST ${B}/statuses`, status],
      [() => api.updateStatus('s1', { label: 'L' }), `PATCH ${B}/statuses/s1`, { label: 'L' }],
      [() => api.deleteStatus('s1'), `DELETE ${B}/statuses/s1`],
      [() => api.listTrainingTypes(), `GET ${B}/training-types`],
      [() => api.createTrainingType(type), `POST ${B}/training-types`, type],
      [() => api.updateTrainingType('t1', type), `PUT ${B}/training-types/t1`, type],
      [() => api.deleteTrainingType('t1'), `DELETE ${B}/training-types/t1`],
    ]);
  });

  it('exports CSV with filters and the GDPR export', async () => {
    const m = mockApi({
      [`GET ${B}/export.csv`]: () =>
        new Response('id\n', {
          headers: { 'Content-Disposition': 'attachment; filename="export.csv"' },
        }),
      [`GET ${B}/me/export`]: () => new Response('{}'),
    });
    const csv = await api.exportMembersCsv({ q: 'x', pole: 'tech', include_deleted: true });
    expect(csv.filename).toBe('export.csv');
    expect(Object.fromEntries(m.calls[0]?.query ?? [])).toEqual({ q: 'x', pole: 'tech' });
    expect((await api.exportMyData()).filename).toBe('my-data.json');
  });

  it('imports CSV as multipart and resolves validation reports', async () => {
    const report = { dry_run: true, valid: 0, errors: [{ line: 2, message: 'bad' }] };
    const m = mockApi({
      [`POST ${B}/import`]: (c: { query: URLSearchParams }) =>
        c.query.get('dry_run') ? problem(422, 'validation_failed', report) : { valid: 1 },
    });
    const file = new File(['a'], 'm.csv', { type: 'text/csv' });
    expect((await api.importMembersCsv(file, true)).errors).toEqual(report.errors);
    expect(m.calls[0]?.body).toBeInstanceOf(FormData);
    expect(await api.importMembersCsv(file, false)).toEqual({ valid: 1 });
    expect(m.calls[1]?.query.has('dry_run')).toBe(false);
  });

  it('rethrows other import failures', async () => {
    const file = new File(['a'], 'm.csv');
    mockApi({ [`POST ${B}/import`]: () => problem(422, 'validation_failed', { fields: {} }) });
    await expect(api.importMembersCsv(file, true)).rejects.toBeInstanceOf(ApiError);
    mockApi({ [`POST ${B}/import`]: () => problem(413, 'payload_too_large') });
    await expect(api.importMembersCsv(file, false)).rejects.toMatchObject({ status: 413 });
  });
});
