import 'i18next';
import type adminFr from './locales/admin.fr.json';
import type borrowingFr from './locales/borrowing.fr.json';
import type dashboardFr from './locales/dashboard.fr.json';
import type devicesFr from './locales/devices.fr.json';
import type discordFr from './locales/discord.fr.json';
import type documentsFr from './locales/documents.fr.json';
import type eventsFr from './locales/events.fr.json';
import type financeFr from './locales/finance.fr.json';
import type fr from './locales/fr.json';
import type hovercardFr from './locales/hovercard.fr.json';
import type inventoryFr from './locales/inventory.fr.json';
import type membersFr from './locales/members.fr.json';
import type notificationsFr from './locales/notifications.fr.json';
import type onboardingFr from './locales/onboarding.fr.json';
import type profileFr from './locales/profile.fr.json';
import type projectsFr from './locales/projects.fr.json';
import type publicFr from './locales/public.fr.json';
import type recruitmentFr from './locales/recruitment.fr.json';
import type salesFr from './locales/sales.fr.json';
import type searchFr from './locales/search.fr.json';
import type signingFr from './locales/signing.fr.json';
import type siteFr from './locales/site.fr.json';
import type uiFr from './locales/ui.fr.json';

declare module 'i18next' {
  interface CustomTypeOptions {
    defaultNS: 'translation';
    resources: {
      translation: typeof fr &
        typeof adminFr &
        typeof publicFr & {
          finance: typeof financeFr;
          sales: typeof salesFr;
          notifications: typeof notificationsFr;
          devices: typeof devicesFr;
          discord: typeof discordFr;
          ui: typeof uiFr;
          hovercard: typeof hovercardFr;
          dashboard: typeof dashboardFr;
          site: typeof siteFr;
          recruitment: typeof recruitmentFr;
          eventsApp: typeof eventsFr;
          projects: typeof projectsFr;
          members: typeof membersFr;
          onboarding: typeof onboardingFr;
          profile: typeof profileFr;
          search: typeof searchFr;
          documents: typeof documentsFr;
          signing: typeof signingFr;
          inventory: typeof inventoryFr;
          borrowing: typeof borrowingFr;
        };
    };
  }
}
