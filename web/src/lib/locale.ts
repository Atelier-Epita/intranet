import type { Lang } from './cookies';

/** BCP 47 locale of React Aria / Intl formatting for an interface language. */
export function ariaLocale(lang: Lang): string {
  return lang === 'en' ? 'en-GB' : 'fr-FR';
}

/** Time zone of the association: every date of the intranet is shown in Paris time. */
export const APP_TIME_ZONE = 'Europe/Paris';
