import { createRootRouteWithContext, HeadContent, Scripts } from '@tanstack/react-router';
import type { ReactNode } from 'react';
import { I18nProvider as AriaI18nProvider } from 'react-aria-components';
import { I18nextProvider, useTranslation } from 'react-i18next';
import { runtimeConfigScript } from '../api/config';
import { PrefsProvider, usePrefs } from '../components/PrefsProvider';
import { ensureI18n } from '../i18n/lazy';
import type { Lang } from '../lib/cookies';
import { SITE_NAME, siteHead } from '../lib/head';
import { ariaLocale } from '../lib/locale';
import type { RouterContext } from '../router';
import globalCss from '../styles/global.css?url';

export const Route = createRootRouteWithContext<RouterContext>()({
  // Public strings must be in place before the shell renders (server and hydration).
  beforeLoad: async ({ context }) => {
    await ensureI18n(context.i18n, context.i18n.language as Lang, 'core');
  },
  // Generic link preview; public pages override it, member pages never do (no private data).
  head: (ctx) => ({
    meta: [
      { charSet: 'utf-8' },
      { name: 'viewport', content: 'width=device-width, initial-scale=1' },
      { title: SITE_NAME },
      ...siteHead(ctx).meta,
    ],
    links: [
      { rel: 'stylesheet', href: globalCss },
      { rel: 'icon', href: '/favicon.svg', type: 'image/svg+xml' },
    ],
    scripts: [{ children: runtimeConfigScript() }],
  }),
  shellComponent: RootShell,
});

function RootShell({ children }: { children: ReactNode }) {
  const { i18n, theme } = Route.useRouteContext();
  return (
    <I18nextProvider i18n={i18n}>
      <PrefsProvider initialTheme={theme}>
        <Document>{children}</Document>
      </PrefsProvider>
    </I18nextProvider>
  );
}

function Document({ children }: { children: ReactNode }) {
  const { t } = useTranslation();
  const { lang, theme } = usePrefs();
  return (
    <html lang={lang} data-theme={theme}>
      <head>
        <meta name="color-scheme" content={theme} />
        {/* Our dark theme is already dark: tell Dark Reader not to invert it again. */}
        {theme === 'dark' && <meta name="darkreader-lock" />}
        <HeadContent />
      </head>
      <body>
        <a className="skip-link" href="#main">
          {t('common.skipToContent')}
        </a>
        {/* React Aria components (dates, tables, menus) follow the interface language. */}
        <AriaI18nProvider locale={ariaLocale(lang)}>{children}</AriaI18nProvider>
        <Scripts />
      </body>
    </html>
  );
}
