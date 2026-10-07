import { describe, expect, it } from 'vitest';
import { createI18n, resources } from '.';

const fr = resources.fr.translation;
const en = resources.en.translation;

const PLURAL_SUFFIX = /_(zero|one|two|few|many|other)$/;

function keys(obj: object, prefix = ''): string[] {
  return Object.entries(obj).flatMap(([k, v]) =>
    typeof v === 'object' && v !== null ? keys(v, `${prefix}${k}.`) : [`${prefix}${k}`],
  );
}

function normalized(obj: object): string[] {
  return [...new Set(keys(obj).map((k) => k.replace(PLURAL_SUFFIX, '')))].sort();
}

describe('translations', () => {
  it('fr and en have identical key sets', () => {
    expect(normalized(en)).toEqual(normalized(fr));
  });

  it('has no empty strings', () => {
    for (const [name, dict] of Object.entries({ fr, en })) {
      const empty = keys(dict).filter((k) => {
        const value = k
          .split('.')
          .reduce<unknown>((o, p) => (o as Record<string, unknown>)[p], dict);
        return typeof value !== 'string' || value.trim() === '';
      });
      expect(empty, name).toEqual([]);
    }
  });

  it('uses the same interpolation variables in both languages', () => {
    const vars = (dict: object) =>
      Object.fromEntries(
        keys(dict).map((k) => {
          const value = k
            .split('.')
            .reduce<unknown>((o, p) => (o as Record<string, unknown>)[p], dict);
          return [
            k.replace(PLURAL_SUFFIX, ''),
            [...String(value).matchAll(/{{(\w+)}}/g)].map((m) => m[1]).sort(),
          ];
        }),
      );
    expect(vars(en)).toEqual(vars(fr));
  });

  it('creates isolated instances with French fallback', () => {
    const a = createI18n('fr');
    const b = createI18n('en');
    expect(a.t('nav.home')).toBe('Accueil');
    expect(b.t('nav.home')).toBe('Home');
    expect(b.t('narrowSearch.count', { count: 2 })).toBe('2 results');
    expect(a.t('narrowSearch.count', { count: 1 })).toBe('1 résultat');
  });
});
