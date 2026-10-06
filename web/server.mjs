// Production SSR server: serves the built client assets and delegates everything else
// to the TanStack Start fetch handler. Configuration: PORT, HOST.
import { serve } from 'srvx/node';
import { staticMiddleware } from 'srvx/static';
import handler from './dist/server/server.js';

const dir = new URL('./dist/client', import.meta.url).pathname;
const hashedAssets = staticMiddleware({ dir, maxAge: 31_536_000, immutable: true });
const publicFiles = staticMiddleware({ dir, maxAge: 3600 });

serve({
  port: Number(process.env.PORT ?? 3000),
  hostname: process.env.HOST ?? '0.0.0.0',
  middleware: [
    (req, next) =>
      (new URL(req.url).pathname.startsWith('/assets/') ? hashedAssets : publicFiles)(req, next),
  ],
  fetch: (req) => handler.fetch(req),
});
