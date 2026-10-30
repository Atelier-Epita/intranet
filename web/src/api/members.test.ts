import { afterEach, describe, expect, it, vi } from 'vitest';
import { mockApi, noContent, page, problem } from '../test/app';
import { ApiError } from './client';
import * as api from './members';

afterEach(() => {
  vi.unstubAllGlobals();
});

const B = '/v1/members';

describe('members api', () => {
  it('adjusts blames through the dedicated route', async () => {
    const m = mockApi({ [`POST ${B}/m1/blames`]: { id: 'm1', blame_count: 1 } });
    const result = await api.adjustMemberBlames('m1', 1);
    expect(result.blame_count).toBe(1);
    expect(m.calls[0]?.body).toEqual({ delta: 1 });
  });

  it('lists and reads members with filters and private flag', async () => {
    const m = mockApi({
      [`GET ${B}`]: page([]),
      [`GET ${B}/m1`]: { id: 'm1' },
      [`GET ${B}/me`]: {},
    });
    await api.listMembers({ q: 'gr', status: 'active', limit: 10, cursor: 'c1' });
    expect(Object.fromEntries(m.calls[0]?.query ?? [])).toEqual({
      q: 'gr',
      status: 'active',
      limit: '10',
      cursor: 'c1',
    });
    await api.getMember('m1');
    expect(m.calls[1]?.query.has('private')).toBe(false);
    await api.getMember('m1', true);
    expect(m.calls[2]?.query.get('private')).toBe('true');
    await api.getMyMember();
    expect(m.find(`GET ${B}/me`)).toHaveLength(1);
  });

  it('reads the public directory by search or IDs', async () => {
    const m = mockApi({ [`GET ${B}/directory`]: page([]) });
    await api.listDirectory({ q: 'gr', limit: 10 });
    await api.listDirectory({ ids: ['a', 'b'] });
    expect(Object.fromEntries(m.calls[0]?.query ?? [])).toEqual({ q: 'gr', limit: '10' });
    expect(Object.fromEntries(m.calls[1]?.query ?? [])).toEqual({ ids: 'a,b' });
  });

  it('sends writes with the right method, path and body', async () => {
    const m = mockApi({
      [`POST ${B}`]: { member: { id: 'm1' } },
      [`PATCH ${B}/m1`]: {},
      [`PUT ${B}/m1/status`]: {},
      [`DELETE ${B}/m1`]: {},
      [`POST ${B}/m1/restore`]: {},
      [`POST ${B}/provisionings/p1/retry`]: {},
      [`POST ${B}/bulk`]: { results: [] },
    });
    await api.createMember({ first_name: 'A', last_name: 'B' });
    await api.updateMember('m1', { pronouns: 'elle' });
    await api.setMemberStatus('m1', 'board');
    await api.deleteMember('m1');
    await api.deleteMember('m1', true);
    await api.restoreMember('m1');
    await api.retryProvisioning('p1');
    await api.bulkMembers({ ids: ['m1'], action: 'delete' });
    expect(m.calls.map((c) => `${c.method} ${c.path}`)).toEqual([
      `POST ${B}`,
      `PATCH ${B}/m1`,
      `PUT ${B}/m1/status`,
      `DELETE ${B}/m1`,
      `DELETE ${B}/m1`,
      `POST ${B}/m1/restore`,
      `POST ${B}/provisionings/p1/retry`,
      `POST ${B}/bulk`,
    ]);
    expect(m.calls[0]?.body).toEqual({ first_name: 'A', last_name: 'B' });
    expect(m.calls[2]?.body).toEqual({ status: 'board' });
    expect(m.calls[3]?.query.has('force')).toBe(false);
    expect(m.calls[4]?.query.get('force')).toBe('true');
    expect(m.calls[7]?.body).toEqual({ ids: ['m1'], action: 'delete' });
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
    expect(m.calls[0]?.query.get('pole')).toBe('tech');
    expect(m.calls[0]?.query.has('include_deleted')).toBe(false);
    const mine = await api.exportMyData();
    expect(mine.filename).toBe('my-data.json');
  });

  it('imports CSV as multipart and resolves validation reports', async () => {
    const report = { dry_run: true, valid: 0, errors: [{ line: 2, message: 'bad' }] };
    const m = mockApi({
      [`POST ${B}/import`]: (c: { query: URLSearchParams }) =>
        c.query.get('dry_run') ? problem(422, 'validation_failed', report) : { valid: 1 },
    });
    const file = new File(['a'], 'm.csv', { type: 'text/csv' });
    const res = await api.importMembersCsv(file, true);
    expect(res.errors).toEqual(report.errors);
    expect(m.calls[0]?.body).toBeInstanceOf(FormData);
    expect(await api.importMembersCsv(file, false)).toEqual({ valid: 1 });
    expect(m.calls[1]?.query.has('dry_run')).toBe(false);
  });

  it('rethrows other import failures', async () => {
    mockApi({ [`POST ${B}/import`]: () => problem(422, 'validation_failed', { fields: {} }) });
    const file = new File(['a'], 'm.csv');
    await expect(api.importMembersCsv(file, true)).rejects.toBeInstanceOf(ApiError);
    mockApi({ [`POST ${B}/import`]: () => problem(413, 'payload_too_large') });
    await expect(api.importMembersCsv(file, false)).rejects.toMatchObject({ status: 413 });
  });

  it('handles member sub-resources', async () => {
    const m = mockApi({
      [`GET ${B}/m1/history`]: page([]),
      [`GET ${B}/m1/terms`]: page([]),
      [`GET ${B}/m1/mandates`]: page([]),
      [`POST ${B}/m1/mandates`]: {},
      [`DELETE ${B}/m1/mandates/x1`]: noContent,
      [`GET ${B}/m1/trainings`]: page([]),
      [`POST ${B}/m1/trainings`]: {},
      [`DELETE ${B}/m1/trainings/v1`]: noContent,
    });
    await api.listHistory('m1', { cursor: 'c' });
    await api.listTerms('m1', {});
    await api.listMandates('m1', {});
    await api.createMandate('m1', { position: 'Président', starts_on: '2026-01-01' });
    await expect(api.deleteMandate('m1', 'x1')).resolves.toBeUndefined();
    await api.listMemberTrainings('m1', { limit: 5 });
    await api.validateTraining('m1', 't1', '2026-01-01T00:00:00Z');
    await api.revokeTraining('m1', 'v1');
    expect(m.calls[0]?.query.get('cursor')).toBe('c');
    expect(m.calls[5]?.query.get('limit')).toBe('5');
    expect(m.calls[6]?.body).toEqual({ training_id: 't1', validated_at: '2026-01-01T00:00:00Z' });
    expect(m.calls).toHaveLength(8);
  });

  it('manages statuses and training types', async () => {
    const m = mockApi({
      [`GET ${B}/statuses`]: page([]),
      [`POST ${B}/statuses`]: {},
      [`PATCH ${B}/statuses/s1`]: {},
      [`DELETE ${B}/statuses/s1`]: noContent,
      [`GET ${B}/training-types`]: page([]),
      [`POST ${B}/training-types`]: {},
      [`PUT ${B}/training-types/t1`]: {},
      [`DELETE ${B}/training-types/t1`]: noContent,
    });
    const status = { key: 'k', label: 'K', auto_renew: true, position: 0 };
    const type = { name: 'Laser', validity_days: 0 };
    await api.listStatuses();
    await api.createStatus(status);
    await api.updateStatus('s1', { label: 'L' });
    await api.deleteStatus('s1');
    await api.listTrainingTypes();
    await api.createTrainingType(type);
    await api.updateTrainingType('t1', type);
    await api.deleteTrainingType('t1');
    expect(m.calls.map((c) => c.method)).toEqual([
      'GET',
      'POST',
      'PATCH',
      'DELETE',
      'GET',
      'POST',
      'PUT',
      'DELETE',
    ]);
    expect(m.calls[2]?.body).toEqual({ label: 'L' });
    expect(m.calls[6]?.body).toEqual(type);
  });
});
