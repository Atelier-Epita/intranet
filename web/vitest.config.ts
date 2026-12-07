import { globSync, readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import viteReact from '@vitejs/plugin-react';
import { defineConfig } from 'vitest/config';

// `vi.mock` only takes effect on modules loaded after it, so files using it keep their own
// worker; every other file shares one, which is much faster.
const mocking = globSync('src/**/*.test.{ts,tsx}').filter((file) =>
  readFileSync(file, 'utf8').includes('vi.mock('),
);

export default defineConfig({
  plugins: [viteReact()],
  resolve: { alias: { '@ui': fileURLToPath(new URL('./src/components/ui', import.meta.url)) } },
  test: {
    environment: 'jsdom',
    globals: true,
    setupFiles: ['./src/test/setup.ts'],
    // Generous limits: long UI flows time out on loaded machines with the defaults.
    testTimeout: 90_000,
    projects: [
      {
        extends: true,
        test: {
          name: 'shared',
          include: ['src/**/*.test.{ts,tsx}'],
          exclude: mocking,
          isolate: false,
        },
      },
      { extends: true, test: { name: 'mocking', include: mocking, isolate: true } },
    ],
    css: { modules: { classNameStrategy: 'non-scoped' } },
    coverage: {
      provider: 'v8',
      include: [
        'src/api/**',
        'src/lib/**',
        'src/components/**',
        'src/i18n/**',
        'src/app/**',
        'src/features/**',
      ],
      // Vendored Untitled UI sources are exercised through the components wrapping them.
      exclude: ['**/*.test.*', '**/*.css', 'src/components/ui/**'],
    },
  },
});
