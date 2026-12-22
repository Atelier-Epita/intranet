import { fileURLToPath } from 'node:url';
import tailwindcss from '@tailwindcss/vite';
import { tanstackStart } from '@tanstack/react-start/plugin/vite';
import viteReact from '@vitejs/plugin-react';
import { defineConfig } from 'vite';

// Without grouping, a member page loads over 130 tiny files, which is slow on a phone network.
const chunkGroups = [
  { name: 'icons', test: /@untitledui[\\/]icons/ },
  { name: 'shared', test: /[\\/]src[\\/]/, minShareCount: 8 },
];

export default defineConfig(({ command }) => ({
  server: { port: 3000 },
  resolve: { alias: { '@ui': fileURLToPath(new URL('./src/components/ui', import.meta.url)) } },
  // Production: bundle every dependency into the SSR output so the runtime image needs no
  // node_modules. Dev keeps externals (CommonJS packages need Node's loader).
  ssr: command === 'build' ? { noExternal: true } : undefined,
  environments: {
    client: {
      build: { rolldownOptions: { output: { codeSplitting: { groups: chunkGroups } } } },
    },
  },
  plugins: [tailwindcss(), tanstackStart(), viteReact()],
}));
