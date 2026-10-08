import viteReact from '@vitejs/plugin-react';
import { defineConfig } from 'vitest/config';

export default defineConfig({
  plugins: [viteReact()],
  test: {
    environment: 'jsdom',
    globals: true,
    setupFiles: ['./src/test/setup.ts'],
    // Generous limits: long UI flows time out on loaded machines with the defaults.
    testTimeout: 30_000,
    include: ['src/**/*.test.{ts,tsx}'],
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
      exclude: ['**/*.test.*', '**/*.css'],
    },
  },
});
