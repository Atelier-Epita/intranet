import '@testing-library/jest-dom/vitest';
import { cleanup, configure } from '@testing-library/react';
import { afterEach } from 'vitest';

// findBy*/waitFor default to 1 s, too short under heavy CPU load.
configure({ asyncUtilTimeout: 10_000 });

afterEach(() => {
  cleanup();
});
