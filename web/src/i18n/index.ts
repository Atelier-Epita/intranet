import { createInstance, type i18n } from 'i18next';
import { initReactI18next } from 'react-i18next';
import type { Lang } from '../lib/cookies';
import en from './locales/en.json';
import financeEn from './locales/finance.en.json';
import financeFr from './locales/finance.fr.json';
import fr from './locales/fr.json';

/** Translations; the finance module keeps its strings in dedicated files. */
export const resources = {
  fr: { translation: { ...fr, finance: financeFr } },
  en: { translation: { ...en, finance: financeEn } },
} as const;

/** Creates an isolated i18next instance (one per SSR request, one in the browser). */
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
