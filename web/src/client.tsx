import { StartClient } from '@tanstack/react-start/client';
import { StrictMode, startTransition } from 'react';
import { hydrateRoot } from 'react-dom/client';
import { preloadI18n } from './i18n/lazy';
import { parsePrefs, readDocumentCookie } from './lib/cookies';

// Same as the default entry, but waits for the public strings so hydration matches the server.
const { lang } = parsePrefs(readDocumentCookie('lang'), readDocumentCookie('theme'));
// Member pages: fetch their strings now instead of after hydration (the route awaits them).
if (location.pathname.startsWith('/app')) preloadI18n(lang, 'app').catch(() => {});
preloadI18n(lang, 'core').then(() => {
  startTransition(() => {
    hydrateRoot(
      document,
      <StrictMode>
        <StartClient />
      </StrictMode>,
    );
  });
});
