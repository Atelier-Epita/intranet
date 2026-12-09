import { createRouter } from '@tanstack/react-router';
import type { i18n } from 'i18next';
import { ErrorView, NotFound } from './components/StatusViews';
import { createLazyI18n } from './i18n/lazy';
import type { Theme } from './lib/cookies';
import { readPrefs } from './lib/prefs';
import { routeTree } from './routeTree.gen';

export interface RouterContext {
  i18n: i18n;
  theme: Theme;
}

/** Creates the router; called once per SSR request and once in the browser. */
export function getRouter() {
  const prefs = readPrefs();
  return createRouter({
    routeTree,
    context: { i18n: createLazyI18n(prefs.lang), theme: prefs.theme } satisfies RouterContext,
    scrollRestoration: true,
    defaultPreload: 'intent',
    defaultNotFoundComponent: NotFound,
    defaultErrorComponent: ErrorView,
  });
}

declare module '@tanstack/react-router' {
  interface Register {
    router: ReturnType<typeof getRouter>;
  }
}
