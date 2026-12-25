import { describe, expect, it, vi } from 'vitest';
import { ApiError } from '../api/client';
import {
  covers,
  grantResource,
  isWildcard,
  parseGrantResource,
  permissionParts,
  validateScope,
} from './arn';
import { formatDate, formatDateTime } from './dates';
import { saveDownload } from './download';
import { compact, PATTERNS, pastDate, problemCode, serverFieldErrors, text } from './forms';

describe('arn', () => {
  it('handles wildcard permissions', () => {
    expect(['*', 'finance.*', 'finance.invoice.*'].every(isWildcard)).toBe(true);
    expect(isWildcard('finance.invoice.read')).toBe(false);
    expect(covers('*', 'finance.invoice.read')).toBe(true);
    expect(covers('finance.*', 'finance.invoice.read')).toBe(true);
    expect(covers('finance.*', 'files.file.read')).toBe(false);
    expect(covers('finance.invoice.read', 'finance.invoice.read_all')).toBe(false);
    expect(grantResource('*', { level: 'organization' })).toBe('atl:*:*:*/*');
    expect(grantResource('finance.*', { level: 'site', site: 'paris' })).toBe(
      'atl:finance:paris:*/*',
    );
    expect(grantResource('finance.invoice.*', { level: 'organization' })).toBe(
      'atl:finance:*:invoice/*',
    );
    expect(parseGrantResource('atl:*:*:*/*')).toEqual({ level: 'organization' });
    expect(parseGrantResource('atl:finance:paris:*/*')).toEqual({ level: 'site', site: 'paris' });
  });

  it('splits permission names', () => {
    expect(permissionParts('members.member.read')).toEqual({
      service: 'members',
      resource: 'member',
      action: 'read',
    });
    expect(permissionParts('x')).toEqual({ service: 'x', resource: '', action: '' });
  });

  it('builds and parses grant resources for each level', () => {
    const p = 'inventory.item.read';
    expect(grantResource(p, { level: 'organization', site: 'paris' })).toBe(
      'atl:inventory:*:item/*',
    );
    expect(grantResource(p, { level: 'site', site: 'paris' })).toBe('atl:inventory:paris:item/*');
    expect(grantResource(p, { level: 'site' })).toBe('atl:inventory:*:item/*');
    expect(grantResource(p, { level: 'resource', id: 'i1' })).toBe('atl:inventory:*:item/i1');
    expect(parseGrantResource('atl:inventory:*:item/*')).toEqual({ level: 'organization' });
    expect(parseGrantResource('atl:inventory:paris:item/*')).toEqual({
      level: 'site',
      site: 'paris',
    });
    expect(parseGrantResource('atl:inventory:*:item/i1')).toEqual({
      level: 'resource',
      site: undefined,
      id: 'i1',
    });
    expect(parseGrantResource('atl:inventory:lyon:item/i1')).toMatchObject({ site: 'lyon' });
    expect(parseGrantResource('weird')).toEqual({ level: 'resource', id: 'weird' });
  });

  it('validates scopes like the server', () => {
    expect(validateScope({ level: 'organization' })).toBeUndefined();
    expect(validateScope({ level: 'site', site: 'paris' })).toBeUndefined();
    expect(validateScope({ level: 'site' })).toBe('site');
    expect(validateScope({ level: 'resource', site: 'Bad Site', id: 'x' })).toBe('site');
    expect(validateScope({ level: 'resource', id: 'a/b' })).toBe('invalid_pattern');
    expect(validateScope({ level: 'resource', id: 'abc' })).toBeUndefined();
  });
});

describe('forms', () => {
  it('extracts server field errors and codes', () => {
    const err = new ApiError({
      type: 'about:blank',
      title: 'x',
      status: 422,
      code: 'validation_failed',
      fields: { name: 'required' },
    });
    expect(serverFieldErrors(err)).toEqual({ name: 'required' });
    expect(serverFieldErrors(new Error('x'))).toEqual({});
    expect(serverFieldErrors(new ApiError({ type: 'a', title: 't', status: 500 }))).toEqual({});
    expect(problemCode(err)).toBe('validation_failed');
    expect(problemCode('nope')).toBeUndefined();
  });

  it('reads trimmed text values', () => {
    const form = new FormData();
    form.set('a', '  hi ');
    expect(text(form, 'a')).toBe('hi');
    expect(text(form, 'missing')).toBe('');
  });

  it('checks patterns and past dates', () => {
    expect(PATTERNS.cidr.test('10.0.0.0/8')).toBe(true);
    expect(PATTERNS.cidr.test('2001:db8::/32')).toBe(true);
    expect(PATTERNS.cidr.test('10.0.0.0')).toBe(false);
    expect(pastDate('')).toBeUndefined();
    expect(pastDate('2000-01-01')).toBeUndefined();
    expect(pastDate('1800-01-01')).toBe('date');
    expect(pastDate('nope')).toBe('date');
    expect(pastDate('2999-01-01')).toBe('date');
  });

  it('compacts objects', () => {
    expect(compact({ a: 1, b: undefined, c: '' })).toEqual({ a: 1, c: '' });
  });
});

describe('dates formatting', () => {
  it('formats instants and dates', () => {
    expect(formatDateTime(undefined, 'fr')).toBe('');
    expect(formatDateTime('2026-03-01T10:00:00Z', 'fr')).toContain('2026');
    expect(formatDate(undefined, 'fr')).toBe('');
    expect(formatDate('2026-03-01', 'en')).toBe('Mar 1, 2026');
    expect(formatDate('2026-03-01T23:30:00Z', 'en')).toBe('Mar 2, 2026');
  });
});

describe('saveDownload', () => {
  it('clicks a temporary link and revokes the URL', () => {
    vi.useFakeTimers();
    const create = vi.fn(() => 'blob:x');
    const revoke = vi.fn();
    vi.stubGlobal('URL', Object.assign(URL, { createObjectURL: create, revokeObjectURL: revoke }));
    const click = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {});
    saveDownload({ blob: new Blob(['x']), filename: 'f.csv' });
    expect(click).toHaveBeenCalled();
    expect(document.querySelector('a[download]')).toBeNull();
    vi.runAllTimers();
    expect(revoke).toHaveBeenCalledWith('blob:x');
  });
});
