import 'i18next';
import type borrowingFr from './locales/borrowing.fr.json';
import type dashboardFr from './locales/dashboard.fr.json';
import type devicesFr from './locales/devices.fr.json';
import type financeFr from './locales/finance.fr.json';
import type fr from './locales/fr.json';
import type inventoryFr from './locales/inventory.fr.json';
import type notificationsFr from './locales/notifications.fr.json';
import type uiFr from './locales/ui.fr.json';

declare module 'i18next' {
  interface CustomTypeOptions {
    defaultNS: 'translation';
    resources: {
      translation: typeof fr & {
        finance: typeof financeFr;
        notifications: typeof notificationsFr;
        devices: typeof devicesFr;
        ui: typeof uiFr;
        dashboard: typeof dashboardFr;
        inventory: typeof inventoryFr;
        borrowing: typeof borrowingFr;
      };
    };
  }
}
