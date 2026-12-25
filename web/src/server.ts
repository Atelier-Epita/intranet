import { getRequest } from '@tanstack/react-start/server';
import handler, { createServerEntry } from '@tanstack/react-start/server-entry';
import { setServerHeaders } from './api/client';
import { forwardedFor } from './ssr/forwardedFor';
import { assignNonce } from './ssr/nonce';
import { securePage } from './ssr/securePage';

// Every API call of a render names the visitor, or they would all share one rate limit.
setServerHeaders(() => {
  const chain = forwardedFor(getRequest());
  return chain ? { 'X-Forwarded-For': chain } : undefined;
});

/** Server entry: renders the page, then sets its content security policy. */
export default createServerEntry({
  async fetch(request, ...rest) {
    // Vite adds its own inline scripts in development.
    if (!import.meta.env.PROD) return handler.fetch(request, ...rest);
    const nonce = assignNonce(request);
    return securePage(await handler.fetch(request, ...rest), nonce);
  },
});
