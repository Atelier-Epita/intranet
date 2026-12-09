import { createInstance, type i18n } from 'i18next';
import { initReactI18next } from 'react-i18next';
import type { Lang } from '../lib/cookies';

/** `core`: public pages (server-rendered). `app`: member area (client-only). */
export type Part = 'core' | 'app';

const loaders: Record<Part, Record<Lang, () => Promise<Record<string, unknown>>>> = {
  core: {
    fr: () => import('./core.fr').then((m) => m.coreFr),
    en: () => import('./core.en').then((m) => m.coreEn),
  },
  app: {
    fr: () => import('./app.fr').then((m) => m.appFr),
    en: () => import('./app.en').then((m) => m.appEn),
  },
};

const loaded = new WeakMap<i18n, Set<string>>();
/** Parts already fetched in this JavaScript context, usable synchronously. */
const fetched = new Map<string, Record<string, unknown>>();

async function fetchPart(part: Part, lng: Lang): Promise<Record<string, unknown>> {
  const key = `${part}:${lng}`;
  const cached = fetched.get(key);
  if (cached) return cached;
  const data = await loaders[part][lng]();
  fetched.set(key, data);
  return data;
}

/**
 * Fetches parts ahead of the router so the browser hydrates with the same strings as the
 * server-rendered HTML (hydrating with missing strings would show raw keys).
 */
export async function preloadI18n(lng: Lang, ...parts: Part[]): Promise<void> {
  await Promise.all(parts.map((part) => fetchPart(part, lng)));
}

/**
 * Creates an i18next instance holding the parts already fetched for `lng`; call
 * {@link ensureI18n} for the others before rendering.
 */
export function createLazyI18n(lng: Lang): i18n {
  const instance = createInstance();
  const done = new Set<string>();
  loaded.set(instance, done);
  const translation: Record<string, unknown> = {};
  for (const part of Object.keys(loaders) as Part[]) {
    const data = fetched.get(`${part}:${lng}`);
    if (data) {
      Object.assign(translation, data);
      done.add(`${part}:${lng}`);
    }
  }
  instance.use(initReactI18next).init({
    resources: { [lng]: { translation } },
    lng,
    fallbackLng: 'fr',
    supportedLngs: ['fr', 'en'],
    initAsync: false,
    interpolation: { escapeValue: false },
  });
  return instance;
}

/** Loads the given parts for `lng` (once per instance). */
export async function ensureI18n(instance: i18n, lng: Lang, ...parts: Part[]): Promise<void> {
  const done = loaded.get(instance) ?? new Set<string>();
  loaded.set(instance, done);
  await Promise.all(
    parts.map(async (part) => {
      const key = `${part}:${lng}`;
      if (done.has(key)) return;
      const data = await fetchPart(part, lng);
      instance.addResourceBundle(lng, 'translation', data, true, true);
      done.add(key);
    }),
  );
}

/** Parts already loaded in any language (to reload them after a language switch). */
export function loadedParts(instance: i18n): Part[] {
  const parts = new Set<Part>();
  for (const key of loaded.get(instance) ?? []) parts.add(key.split(':')[0] as Part);
  return [...parts];
}
