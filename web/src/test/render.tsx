import { render } from '@testing-library/react';
import type { ReactElement } from 'react';
import { I18nProvider as AriaI18nProvider } from 'react-aria-components';
import { I18nextProvider } from 'react-i18next';
import { createI18n } from '../i18n';
import type { Lang } from '../lib/cookies';
import { ariaLocale } from '../lib/locale';

/** Renders `ui` inside an i18n provider (French by default). */
export function renderWithI18n(ui: ReactElement, lang: Lang = 'fr') {
  const i18n = createI18n(lang);
  return {
    i18n,
    ...render(
      <I18nextProvider i18n={i18n}>
        <AriaI18nProvider locale={ariaLocale(lang)}>{ui}</AriaI18nProvider>
      </I18nextProvider>,
    ),
  };
}

/** Builds a JSON `Response`. */
export function jsonResponse(body: unknown, init: ResponseInit = {}): Response {
  return new Response(JSON.stringify(body), {
    status: 200,
    headers: { 'Content-Type': 'application/json' },
    ...init,
  });
}
