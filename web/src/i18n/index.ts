import { createInstance, type i18n } from 'i18next';
import { initReactI18next } from 'react-i18next';
import type { Lang } from '../lib/cookies';
import adminEn from './locales/admin.en.json';
import adminFr from './locales/admin.fr.json';
import borrowingEn from './locales/borrowing.en.json';
import borrowingFr from './locales/borrowing.fr.json';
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
import inventoryEn from './locales/inventory.en.json';
import inventoryFr from './locales/inventory.fr.json';
import membersEn from './locales/members.en.json';
import membersFr from './locales/members.fr.json';
import notificationsEn from './locales/notifications.en.json';
import notificationsFr from './locales/notifications.fr.json';
import ordersEn from './locales/orders.en.json';
import ordersFr from './locales/orders.fr.json';
import profileEn from './locales/profile.en.json';
import profileFr from './locales/profile.fr.json';
import projectsEn from './locales/projects.en.json';
import projectsFr from './locales/projects.fr.json';
import publicEn from './locales/public.en.json';
import publicFr from './locales/public.fr.json';
import recruitmentEn from './locales/recruitment.en.json';
import recruitmentFr from './locales/recruitment.fr.json';
import searchEn from './locales/search.en.json';
import searchFr from './locales/search.fr.json';
import siteEn from './locales/site.en.json';
import siteFr from './locales/site.fr.json';
import uiEn from './locales/ui.en.json';
import uiFr from './locales/ui.fr.json';

/**
 * Translations; modules and the shared UI components (`ui`) keep their strings in dedicated
 * files (members, inventory, borrowing, events, projects…). `admin` (roles, audit, API keys…) and `public` (home, login, legal pages) hold several
 * top-level sections each.
 */
export const resources = {
  fr: {
    translation: {
      ...fr,
      ...adminFr,
      ...publicFr,
      finance: financeFr,
      notifications: notificationsFr,
      devices: devicesFr,
      ui: uiFr,
      dashboard: dashboardFr,
      site: siteFr,
      recruitment: recruitmentFr,
      eventsApp: eventsFr,
      projects: projectsFr,
      orders: ordersFr,
      members: membersFr,
      profile: profileFr,
      search: searchFr,
      inventory: inventoryFr,
      borrowing: borrowingFr,
    },
  },
  en: {
    translation: {
      ...en,
      ...adminEn,
      ...publicEn,
      finance: financeEn,
      notifications: notificationsEn,
      devices: devicesEn,
      ui: uiEn,
      dashboard: dashboardEn,
      site: siteEn,
      recruitment: recruitmentEn,
      eventsApp: eventsEn,
      projects: projectsEn,
      orders: ordersEn,
      members: membersEn,
      profile: profileEn,
      search: searchEn,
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
