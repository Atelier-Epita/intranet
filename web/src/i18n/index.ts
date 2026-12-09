import { createInstance, type i18n } from 'i18next';
import { initReactI18next } from 'react-i18next';
import type { Lang } from '../lib/cookies';
import { resources } from './resources';

export { resources };

/**
 * Creates an isolated i18next instance with every translation loaded (tests only; the
 * application uses `createLazyI18n` from `./lazy` to keep the bundles small).
 */
export function createI18n(lng: Lang): i18n {
  const instance = createInstance();
  instance.use(initReactI18next).init({
    resources,
    lng,
    fallbackLng: 'fr',
    supportedLngs: ['fr', 'en'],
    initAsync: false,
    interpolation: { escapeValue: false },
  });
  return instance;
}
