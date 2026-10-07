import { createIsomorphicFn } from '@tanstack/react-start';
import { getCookie } from '@tanstack/react-start/server';
import { parsePrefs, readDocumentCookie } from './cookies';

/** Reads preferences from the request cookies (server) or `document.cookie` (client). */
export const readPrefs = createIsomorphicFn()
  .server(() => parsePrefs(getCookie('lang'), getCookie('theme')))
  .client(() => parsePrefs(readDocumentCookie('lang'), readDocumentCookie('theme')));
