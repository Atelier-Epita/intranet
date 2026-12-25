import '@testing-library/jest-dom/vitest';
import { cleanup, configure } from '@testing-library/react';
import { toast } from 'sonner';
import { afterEach, vi } from 'vitest';
import { setAdminMode } from '../api/adminMode';

// findBy*/waitFor default to 1 s, too short under heavy CPU load.
configure({ asyncUtilTimeout: 10_000 });

// jsdom only captures pointers it knows about, which synthetic events never register.
Element.prototype.setPointerCapture = () => {};
Element.prototype.releasePointerCapture = () => {};
Element.prototype.hasPointerCapture = () => false;

// jsdom evaluates media queries for a desktop window: tests opt in with `vi.stubGlobal`.
Object.defineProperty(window, 'matchMedia', {
  value: undefined,
  writable: true,
  configurable: true,
});

// jsdom logs "Not implemented" on every scrollTo call.
window.scrollTo = () => {};

// Test files share a worker (see vitest.config.ts): reset what survives `cleanup()`.
afterEach(() => {
  cleanup();
  setAdminMode(false);
  toast.dismiss();
  document.querySelector('[data-live-announcer]')?.remove();
  vi.useRealTimers();
  vi.unstubAllGlobals();
  vi.unstubAllEnvs();
  vi.restoreAllMocks();
  vi.clearAllMocks();
  localStorage.clear();
  sessionStorage.clear();
});
