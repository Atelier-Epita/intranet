import { afterEach, describe, expect, it } from 'vitest';
import { createI18n } from '../i18n';
import {
  MAX_DESCRIPTION_BYTES,
  MAX_TITLE_BYTES,
  memberHead,
  pageHead,
  plainText,
  siteHead,
  socialMeta,
  truncateBytes,
} from './head';

const bytes = (s: string) => new TextEncoder().encode(s).length;
const content = (meta: object[], key: string) =>
  (meta as Array<{ name?: string; property?: string; content?: string }>).find(
    (m) => m.name === key || m.property === key,
  )?.content;

afterEach(() => {
  delete window.__ATELIER_WEB_URL__;
});

describe('truncateBytes', () => {
  it('keeps short text and collapses whitespace', () => {
    expect(truncateBytes('  Atelier \n ouvert ', 70)).toBe('Atelier ouvert');
  });

  it('cuts on a word boundary within the byte budget', () => {
    const out = truncateBytes('Soirée découverte de la découpe laser et de l’impression 3D', 40);
    expect(bytes(out)).toBeLessThanOrEqual(40);
    expect(out.endsWith('…')).toBe(true);
    expect(out).toBe('Soirée découverte de la découpe…');
  });

  it('never splits a multi-byte character or an emoji', () => {
    const out = truncateBytes('é'.repeat(100), 11);
    expect(out).toBe('éééé…');
    const emoji = truncateBytes('👩‍🔧'.repeat(20), 30);
    expect(bytes(emoji)).toBeLessThanOrEqual(30);
    expect(emoji.replace('…', '').length % '👩‍🔧'.length).toBe(0);
  });
});

describe('plainText', () => {
  it('strips tags and Markdown marks', () => {
    expect(plainText('# Titre\n**Gras** et <b>html</b> [lien](https://x.org)\n- point')).toBe(
      'Titre Gras et html lien point',
    );
  });
});

describe('socialMeta', () => {
  it('emits absolute OpenGraph tags within Discord limits', () => {
    window.__ATELIER_WEB_URL__ = 'https://atelier.example.org';
    const meta = socialMeta({
      title: 't'.repeat(200),
      description: 'd '.repeat(400),
      path: '/events/e1',
      lang: 'fr',
    });
    expect(bytes(content(meta, 'og:title') ?? '')).toBeLessThanOrEqual(MAX_TITLE_BYTES);
    expect(bytes(content(meta, 'og:description') ?? '')).toBeLessThanOrEqual(MAX_DESCRIPTION_BYTES);
    expect(content(meta, 'og:url')).toBe('https://atelier.example.org/events/e1');
    expect(content(meta, 'og:image')).toBe('https://atelier.example.org/og-image.png');
    expect(content(meta, 'og:image:width')).toBe('512');
    expect(content(meta, 'og:site_name')).toBe("L'Atelier");
    expect(content(meta, 'og:locale')).toBe('fr_FR');
    expect(content(meta, 'twitter:card')).toBe('summary');
    expect(content(meta, 'theme-color')).toBe('#fab60a');
  });

  it('omits the URL when the site URL is not configured', () => {
    const meta = socialMeta({ title: 'a', description: 'b', path: '/', lang: 'en' });
    expect(content(meta, 'og:url')).toBeUndefined();
    expect(content(meta, 'og:image')).toBe('/og-image.png');
    expect(content(meta, 'og:locale')).toBe('en_GB');
  });
});

describe('route heads', () => {
  it('site card is generic', () => {
    const { meta } = siteHead({ match: { context: { i18n: createI18n('fr') } } });
    expect(content(meta, 'og:title')).toBe("L'Atelier");
  });

  it('member head only sets a title', () => {
    const match = { context: { i18n: createI18n('fr') } };
    expect(memberHead('app.modules.borrowing')({ match })).toEqual({
      meta: [{ title: "Emprunts — L'Atelier" }],
    });
  });

  it('page head uses the page title, path and description', () => {
    const { meta } = pageHead('events', (t) => t('events.lead'))({
      match: { context: { i18n: createI18n('fr') }, pathname: '/events' },
    });
    expect(meta[0]).toEqual({ title: "Événements — L'Atelier" });
    expect(content(meta, 'og:description')).toBe(createI18n('fr').t('events.lead'));
  });
});
