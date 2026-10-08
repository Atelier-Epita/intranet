import 'i18next';
import type financeFr from './locales/finance.fr.json';
import type fr from './locales/fr.json';
import type notificationsFr from './locales/notifications.fr.json';

declare module 'i18next' {
  interface CustomTypeOptions {
    defaultNS: 'translation';
    resources: {
      translation: typeof fr & { finance: typeof financeFr; notifications: typeof notificationsFr };
    };
  }
}
