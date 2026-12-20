import { afterEach, describe, expect, it, vi } from 'vitest';
import { apiBaseUrl, publicApiUrl, publicWebUrl, runtimeConfigScript } from './config';

afterEach(() => {
  delete window.__ATELIER_API_URL__;
  delete window.__ATELIER_WEB_URL__;
  vi.unstubAllEnvs();
});

describe('publicApiUrl', () => {
  it('prefers the runtime value handed over by the server to the build-time one', () => {
    vi.stubEnv('VITE_API_URL', 'http://localhost:8080');
    window.__ATELIER_API_URL__ = 'https://api.example.org/';
    expect(publicApiUrl()).toBe('https://api.example.org');
    expect(apiBaseUrl()).toBe('https://api.example.org');
  });

  it('falls back to the build-time value without a runtime one', () => {
    vi.stubEnv('VITE_API_URL', 'https://build.example.org/');
    expect(publicApiUrl()).toBe('https://build.example.org');
  });
});

describe('runtimeConfigScript', () => {
  it('assigns the trimmed public API URL to the window', () => {
    window.__ATELIER_API_URL__ = 'https://api.example.org/';
    expect(runtimeConfigScript()).toBe('window.__ATELIER_API_URL__="https://api.example.org";');
  });

  it('escapes markup so the URL cannot close the script tag', () => {
    window.__ATELIER_API_URL__ = 'https://x.example.org/</script><script>alert(1)';
    const script = runtimeConfigScript();
    expect(script).not.toContain('</script>');
    const literal = script.slice('window.__ATELIER_API_URL__='.length, -1);
    expect(JSON.parse(literal)).toBe('https://x.example.org/</script><script>alert(1)');
  });
});

describe('publicWebUrl', () => {
  it('is handed over with the API URL when configured', () => {
    expect(publicWebUrl()).toBe('');
    window.__ATELIER_API_URL__ = 'https://api.example.org';
    window.__ATELIER_WEB_URL__ = 'https://www.example.org/';
    expect(publicWebUrl()).toBe('https://www.example.org');
    expect(runtimeConfigScript()).toBe(
      'window.__ATELIER_API_URL__="https://api.example.org";window.__ATELIER_WEB_URL__="https://www.example.org";',
    );
  });
});
