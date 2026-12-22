import type { i18n, ParseKeys } from 'i18next';
import { publicWebUrl } from '../api/config';

type MetaKey = 'home' | 'events' | 'legal' | 'privacy' | 'login' | 'recruitment' | 'signed';

/** A `<meta>` (or `<title>`) entry of a route `head`. */
export type MetaTag =
  | { title: string }
  | { name: string; content: string }
  | { property: string; content: string };

export const SITE_NAME = "L'Atelier";
/** Brand yellow (`--color-brand-500`): browser chrome and the Discord embed bar. */
export const THEME_COLOR = '#fab60a';
/** Preview image: the logo on paper, square for `summary` cards. */
export const OG_IMAGE = { path: '/og-image.png', width: 512, height: 512 } as const;
/** Discord shows at most this many bytes of a title / description. */
export const MAX_TITLE_BYTES = 70;
export const MAX_DESCRIPTION_BYTES = 350;

const ELLIPSIS = '…';
const encoder = new TextEncoder();
const byteLength = (s: string) => encoder.encode(s).length;

function graphemes(text: string): string[] {
  if (typeof Intl !== 'undefined' && 'Segmenter' in Intl) {
    const segmenter = new Intl.Segmenter(undefined, { granularity: 'grapheme' });
    return Array.from(segmenter.segment(text), (s) => s.segment);
  }
  return Array.from(text);
}

/**
 * Collapses whitespace and shortens `text` to at most `max` UTF-8 bytes, ellipsis included,
 * never splitting a character and preferring a word boundary.
 */
export function truncateBytes(text: string, max: number): string {
  const clean = text.replace(/\s+/g, ' ').trim();
  if (byteLength(clean) <= max) return clean;
  const budget = max - byteLength(ELLIPSIS);
  let out = '';
  let used = 0;
  for (const g of graphemes(clean)) {
    const size = byteLength(g);
    if (used + size > budget) break;
    out += g;
    used += size;
  }
  const space = out.lastIndexOf(' ');
  if (space > out.length * 0.6) out = out.slice(0, space);
  return `${out.replace(/[\s.,;:!?…-]+$/u, '')}${ELLIPSIS}`;
}

/** Plain text of a user-written description: tags, Markdown marks and link targets removed. */
export function plainText(text: string): string {
  return text
    .replace(/<[^>]*>/g, ' ')
    .replace(/!?\[([^\]]*)\]\([^)]*\)/g, '$1')
    .replace(/^\s{0,3}(#{1,6}|>|[-*+]|\d+\.)\s+/gm, '')
    .replace(/[*_~`]+/g, '')
    .replace(/\s+/g, ' ')
    .trim();
}

/** Absolute URL of a site path; the bare path when `PUBLIC_WEB_URL` is not configured. */
export function siteUrl(path: string): string {
  return `${publicWebUrl()}${path}`;
}

export interface SocialCard {
  title: string;
  description: string;
  /** Canonical site path (no query string). */
  path: string;
  lang: string;
}

/**
 * OpenGraph / Twitter tags of a page, within Discord's limits. Rendered on the server for
 * everyone: nothing depends on the user agent, so crawlers only ever see public data.
 */
export function socialMeta({ title, description, path, lang }: SocialCard): MetaTag[] {
  const ogTitle = truncateBytes(title, MAX_TITLE_BYTES);
  const ogDescription = truncateBytes(description, MAX_DESCRIPTION_BYTES);
  const base = publicWebUrl();
  return [
    { name: 'description', content: ogDescription },
    { name: 'theme-color', content: THEME_COLOR },
    { property: 'og:site_name', content: SITE_NAME },
    { property: 'og:type', content: 'website' },
    { property: 'og:title', content: ogTitle },
    { property: 'og:description', content: ogDescription },
    ...(base ? [{ property: 'og:url', content: `${base}${path}` }] : []),
    { property: 'og:image', content: siteUrl(OG_IMAGE.path) },
    { property: 'og:image:width', content: String(OG_IMAGE.width) },
    { property: 'og:image:height', content: String(OG_IMAGE.height) },
    { property: 'og:image:alt', content: SITE_NAME },
    { property: 'og:locale', content: lang === 'en' ? 'en_GB' : 'fr_FR' },
    { name: 'twitter:card', content: 'summary' },
    { name: 'twitter:title', content: ogTitle },
    { name: 'twitter:description', content: ogDescription },
  ];
}

interface HeadArgs {
  match: { context: { i18n: i18n }; pathname: string };
}

/** Generic site card (root route, hence every member-area page: never page-specific). */
export function siteHead({ match }: { match: { context: { i18n: i18n } } }) {
  const { t, language } = match.context.i18n;
  return {
    meta: socialMeta({
      title: SITE_NAME,
      description: t('home.metaDescription'),
      path: '/',
      lang: language,
    }),
  };
}

/**
 * Builds the `head` of a member page: its translated title only. Never pass record names, which
 * are private data.
 */
export function memberHead(titleKey: ParseKeys) {
  return ({ match }: { match: { context: { i18n: i18n } } }) => ({
    meta: [{ title: `${match.context.i18n.t(titleKey)} — ${SITE_NAME}` }],
  });
}

/** Builds a route `head`: translated title, description and link preview of a public page. */
export function pageHead(key: MetaKey, description?: (t: i18n['t']) => string) {
  return ({ match }: HeadArgs) => {
    const { t, language } = match.context.i18n;
    const title = t(`${key}.metaTitle`);
    const meta: MetaTag[] = [
      { title },
      ...socialMeta({
        title,
        description: description ? description(t) : t('home.metaDescription'),
        path: match.pathname,
        lang: language,
      }),
    ];
    return { meta };
  };
}
