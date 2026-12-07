import { vi } from 'vitest';

function credential(id: string): Credential {
  return { toJSON: () => ({ id, type: 'public-key' }) } as unknown as Credential;
}

/**
 * Fakes the WebAuthn browser API: options are "parsed" as is and `navigator.credentials` returns
 * credentials whose JSON form is `{ id, type }` (`new-passkey` when created, `passkey-1` when used).
 */
export function mockPasskeys() {
  const create = vi.fn(
    async (_options?: CredentialCreationOptions): Promise<Credential | null> =>
      credential('new-passkey'),
  );
  const get = vi.fn(
    async (_options?: CredentialRequestOptions): Promise<Credential | null> =>
      credential('passkey-1'),
  );
  vi.stubGlobal('PublicKeyCredential', {
    parseCreationOptionsFromJSON: (json: unknown) => json,
    parseRequestOptionsFromJSON: (json: unknown) => json,
  });
  Object.defineProperty(navigator, 'credentials', { value: { create, get }, configurable: true });
  return { create, get };
}

/** Removes the fake WebAuthn API: the browser then has no passkey support. */
export function removePasskeys() {
  Object.defineProperty(navigator, 'credentials', { value: undefined, configurable: true });
}
