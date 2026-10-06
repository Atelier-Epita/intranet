import { describe, expect, it } from 'vitest';
import { member } from '../../test/fixtures';
import { EMPTY_MEMBER, toInput, toPatch, validateMember, valuesOf } from './memberForm';

describe('memberForm', () => {
  it('reads member values with defaults', () => {
    const v = valuesOf(member({ locale: 'de', pronouns: undefined, private: { phone: '0102' } }));
    expect(v).toMatchObject({ locale: '', pronouns: '', phone: '0102', personal_email: '' });
    expect(valuesOf(member({ locale: 'en' })).locale).toBe('en');
  });

  it('validates like the server', () => {
    const long = 'x'.repeat(65);
    expect(
      validateMember(
        {
          ...EMPTY_MEMBER,
          first_name: long,
          personal_email: 'bad',
          phone: '12',
          birth_date: '2999-01-01',
          pronouns: 'y'.repeat(33),
          display_name: long,
        },
        'create',
      ),
    ).toEqual({
      first_name: 'max',
      last_name: 'required',
      personal_email: 'email',
      phone: 'phone',
      birth_date: 'date',
      pronouns: 'max',
      display_name: 'max',
    });
    expect(validateMember({ ...EMPTY_MEMBER, birth_date: '1800-01-01' }, 'self')).toEqual({
      birth_date: 'date',
    });
  });

  it('builds the creation input with optional fields omitted', () => {
    expect(toInput({ ...EMPTY_MEMBER, first_name: ' A ', last_name: 'B', phone: ' ' })).toEqual({
      first_name: 'A',
      last_name: 'B',
      display_name: undefined,
      pronouns: undefined,
      locale: undefined,
      personal_email: undefined,
      phone: undefined,
      birth_date: undefined,
      poles: [],
      site_ids: [],
      status: undefined,
    });
  });

  it('patches changed fields only, by mode', () => {
    const initial = valuesOf(member());
    const changed = { ...initial, first_name: 'G', phone: '01 02 03', pronouns: ' elle ' };
    expect(toPatch(changed, initial, 'self', false)).toEqual({ pronouns: 'elle' });
    expect(toPatch(changed, initial, 'admin', true)).toEqual({
      pronouns: 'elle',
      phone: '01 02 03',
      first_name: 'G',
    });
  });
});
