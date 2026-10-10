import { fileURLToPath } from 'node:url';
import tailwindcss from '@tailwindcss/vite';
import { tanstackStart } from '@tanstack/react-start/plugin/vite';
import viteReact from '@vitejs/plugin-react';
import { defineConfig } from 'vite';

export default defineConfig(({ command }) => ({
  server: { port: 3000 },
  resolve: { alias: { '@ui': fileURLToPath(new URL('./src/components/ui', import.meta.url)) } },
  // Production: bundle every dependency into the SSR output so the runtime image needs no
  // node_modules. Dev keeps externals (CommonJS packages need Node's loader).
  ssr: command === 'build' ? { noExternal: true } : undefined,
  plugins: [tailwindcss(), tanstackStart(), viteReact()],
}));
