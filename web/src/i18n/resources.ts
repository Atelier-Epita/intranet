import { appEn } from './app.en';
import { appFr } from './app.fr';
import { coreEn } from './core.en';
import { coreFr } from './core.fr';

/**
 * Every translation, merged. Used by tests and by the typed key declaration; the app itself
 * loads the `core` and `app` parts separately (see `lazy.ts`).
 */
export const resources = {
  fr: { translation: { ...coreFr, ...appFr } },
  en: { translation: { ...coreEn, ...appEn } },
} as const;
