// Production SSR server: serves the built client assets and delegates everything else
// to the TanStack Start fetch handler (src/server.ts). Configuration: PORT, HOST, PUBLIC_WEB_URL (https enables HSTS).
import { serve } from 'srvx/node';
import { staticMiddleware } from 'srvx/static';
import handler from './dist/server/server.js';

const dir = new URL('./dist/client', import.meta.url).pathname;
const hashedAssets = staticMiddleware({ dir, maxAge: 31_536_000, immutable: true });
const publicFiles = staticMiddleware({ dir, maxAge: 3600 });

const https = process.env.PUBLIC_WEB_URL?.startsWith('https://');
const FILE_CSP = "default-src 'none'; frame-ancestors 'self'";
const securityHeaders = {
  'X-Content-Type-Options': 'nosniff',
  'Referrer-Policy': 'strict-origin-when-cross-origin',
  'Permissions-Policy':
    'camera=(self), microphone=(), geolocation=(), payment=(), usb=(), serial=(), bluetooth=()',
  ...(process.env.NODE_ENV === 'production' &&
    https && { 'Strict-Transport-Security': 'max-age=63072000' }),
};

serve({
  port: Number(process.env.PORT ?? 3000),
  hostname: process.env.HOST ?? '0.0.0.0',
  middleware: [
    async (_req, next) => {
      const res = await next();
      const secure = (headers) => {
        for (const [name, value] of Object.entries(securityHeaders)) headers.set(name, value);
        // Pages come with their own policy (src/ssr/csp.ts); nothing else needs to load anything.
        if (!headers.has('Content-Security-Policy'))
          headers.set('Content-Security-Policy', FILE_CSP);
        return headers;
      };
      try {
        // In place: re-wrapping a streamed body crashes the process when the client disconnects.
        secure(res.headers);
        return res;
      } catch {
        // Redirects have immutable headers (and no body to stream).
        return new Response(res.body, {
          status: res.status,
          headers: secure(new Headers(res.headers)),
        });
      }
    },
    (req, next) =>
      (new URL(req.url).pathname.startsWith('/assets/') ? hashedAssets : publicFiles)(req, next),
  ],
  fetch: (req) => handler.fetch(req),
});
