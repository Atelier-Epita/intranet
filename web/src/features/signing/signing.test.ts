import { describe, expect, it } from 'vitest';
import { embedOutcome, embedSigningUrl, signingOrigin } from './signing';

const session = { token: 'a/b', signing_url: 'https://sign.test/sign/a', qr: '' };

describe('Documenso embedding', () => {
  it('builds the embedded signing URL with its options in the hash', () => {
    const url = new URL(embedSigningUrl(session, 'fr-FR'));
    expect(url.origin).toBe('https://sign.test');
    expect(url.pathname).toBe('/embed/sign/a%2Fb');
    expect(JSON.parse(decodeURIComponent(atob(url.hash.slice(1))))).toEqual({
      language: 'fr',
      allowDocumentRejection: true,
    });
    expect(embedSigningUrl(session, 'en')).toContain('#');
    expect(signingOrigin(session)).toBe('https://sign.test');
  });

  it('only trusts closing messages from the signing origin', () => {
    const msg = (origin: string, data: unknown) => new MessageEvent('message', { origin, data });
    const o = 'https://sign.test';
    expect(embedOutcome(msg(o, { action: 'document-completed' }), o)).toBe('completed');
    expect(embedOutcome(msg(o, { action: 'document-rejected' }), o)).toBe('rejected');
    expect(embedOutcome(msg(o, { action: 'document-ready' }), o)).toBeNull();
    expect(embedOutcome(msg(o, 'document-completed'), o)).toBeNull();
    expect(embedOutcome(msg(o, null), o)).toBeNull();
    expect(embedOutcome(msg('https://evil.test', { action: 'document-completed' }), o)).toBeNull();
  });
});

describe('embedOutcome origin', () => {
  const outcome = (origin: string) =>
    embedOutcome(
      new MessageEvent('message', { origin, data: { action: 'document-completed' } }),
      'https://sign.test',
    );

  it('accepts the exact origin only', () => {
    expect(outcome('https://sign.test')).toBe('completed');
    for (const origin of [
      'http://sign.test',
      'https://sign.test.evil.test',
      'https://sign.test:8443',
      'https://a.sign.test',
      'null',
      '',
    ]) {
      expect(outcome(origin)).toBeNull();
    }
  });
});
