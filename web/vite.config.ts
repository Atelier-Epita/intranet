import { tanstackStart } from '@tanstack/react-start/plugin/vite';
import viteReact from '@vitejs/plugin-react';
import { defineConfig } from 'vite';

export default defineConfig(({ command }) => ({
  server: { port: 3000 },
  // Production: bundle every dependency into the SSR output so the runtime image needs no
  // node_modules. Dev keeps externals (CommonJS packages need Node's loader).
  ssr: command === 'build' ? { noExternal: true } : undefined,
  plugins: [tanstackStart(), viteReact()],
}));
