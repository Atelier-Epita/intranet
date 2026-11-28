import '@testing-library/jest-dom/vitest';
import { cleanup, configure } from '@testing-library/react';
import { afterEach } from 'vitest';

// findBy*/waitFor default to 1 s, too short under heavy CPU load.
configure({ asyncUtilTimeout: 10_000 });

// jsdom lacks pointer capture (used by toasts and drag interactions).
if (!Element.prototype.setPointerCapture) {
  Element.prototype.setPointerCapture = () => {};
  Element.prototype.releasePointerCapture = () => {};
  Element.prototype.hasPointerCapture = () => false;
}

// jsdom logs "Not implemented" on every scrollTo call.
window.scrollTo = () => {};

afterEach(() => {
  cleanup();
});
