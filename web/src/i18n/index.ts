import { createInstance, type i18n } from 'i18next';
import { initReactI18next } from 'react-i18next';
import type { Lang } from '../lib/cookies';
import borrowingEn from './locales/borrowing.en.json';
import borrowingFr from './locales/borrowing.fr.json';
import dashboardEn from './locales/dashboard.en.json';
import dashboardFr from './locales/dashboard.fr.json';
import devicesEn from './locales/devices.en.json';
import devicesFr from './locales/devices.fr.json';
import en from './locales/en.json';
import financeEn from './locales/finance.en.json';
import financeFr from './locales/finance.fr.json';
import fr from './locales/fr.json';
import inventoryEn from './locales/inventory.en.json';
import inventoryFr from './locales/inventory.fr.json';
import notificationsEn from './locales/notifications.en.json';
import notificationsFr from './locales/notifications.fr.json';
import uiEn from './locales/ui.en.json';
import uiFr from './locales/ui.fr.json';

/**
 * Translations; the finance, notifications, devices, inventory and borrowing modules and the shared UI components (`ui`)
 * keep their strings in dedicated files.
 */
export const resources = {
  fr: {
    translation: {
      ...fr,
      finance: financeFr,
      notifications: notificationsFr,
      devices: devicesFr,
      ui: uiFr,
      dashboard: dashboardFr,
      inventory: inventoryFr,
      borrowing: borrowingFr,
    },
  },
  en: {
    translation: {
      ...en,
      finance: financeEn,
      notifications: notificationsEn,
      devices: devicesEn,
      ui: uiEn,
      dashboard: dashboardEn,
      inventory: inventoryEn,
      borrowing: borrowingEn,
    },
  },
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
