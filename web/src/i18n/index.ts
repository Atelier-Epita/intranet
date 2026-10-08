import { createInstance, type i18n } from 'i18next';
import { initReactI18next } from 'react-i18next';
import type { Lang } from '../lib/cookies';
import dashboardEn from './locales/dashboard.en.json';
import dashboardFr from './locales/dashboard.fr.json';
import devicesEn from './locales/devices.en.json';
import devicesFr from './locales/devices.fr.json';
import en from './locales/en.json';
import eventsEn from './locales/events.en.json';
import eventsFr from './locales/events.fr.json';
import financeEn from './locales/finance.en.json';
import financeFr from './locales/finance.fr.json';
import fr from './locales/fr.json';
import notificationsEn from './locales/notifications.en.json';
import notificationsFr from './locales/notifications.fr.json';
import projectsEn from './locales/projects.en.json';
import projectsFr from './locales/projects.fr.json';
import uiEn from './locales/ui.en.json';
import uiFr from './locales/ui.fr.json';

/**
 * Translations; the finance, notifications, devices, events and projects modules and the shared UI
 * components (`ui`) keep their strings in dedicated files.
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
      eventsApp: eventsFr,
      projects: projectsFr,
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
      eventsApp: eventsEn,
      projects: projectsEn,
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
