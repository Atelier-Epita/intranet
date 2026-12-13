// Initialises the global i18next instance with the French resources so previews show real UI copy.
import i18n from 'i18next';
import { initReactI18next } from 'react-i18next';
import { resources } from '../web/src/i18n/resources';

void i18n.use(initReactI18next).init({
  resources,
  lng: 'fr',
  fallbackLng: 'fr',
  initAsync: false,
  interpolation: { escapeValue: false },
});

export const previewI18nReady = true;
