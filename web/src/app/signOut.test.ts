import { describe, expect, it } from 'vitest';
import { endSessionUrl } from './signOut';

const https = new URL('https://intranet.test/app');
const dev = new URL('http://localhost:3000/app');

describe('endSessionUrl', () => {
  it('accepts HTTPS, and HTTP only on the host of a site served over HTTP', () => {
    expect(endSessionUrl('https://idp.test/logout?x=1', https)).toBe('https://idp.test/logout?x=1');
    expect(endSessionUrl('http://localhost:8180/logout', dev)).toBe('http://localhost:8180/logout');
    expect(endSessionUrl('http://intranet.test/logout', https)).toBeUndefined();
    expect(endSessionUrl('http://idp.test/logout', dev)).toBeUndefined();
  });

  it.each([undefined, '', '/logout', 'javascript:alert(1)', 'data:text/html,x', 3])(
    'refuses %s',
    (value) => expect(endSessionUrl(value, dev)).toBeUndefined(),
  );
});
