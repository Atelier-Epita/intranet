import { ApiError } from '../api/client';

/** Longest second factor name accepted by the API. */
export const FACTOR_NAME_MAX_LENGTH = 64;

/** True when the browser can create and use passkeys from the server's JSON options. */
export function passkeysSupported(): boolean {
  return (
    typeof PublicKeyCredential !== 'undefined' &&
    typeof PublicKeyCredential.parseCreationOptionsFromJSON === 'function' &&
    typeof PublicKeyCredential.parseRequestOptionsFromJSON === 'function' &&
    Boolean(navigator.credentials)
  );
}

function credentialJSON(credential: Credential | null) {
  if (!credential) throw new DOMException('The browser returned no passkey.', 'NotAllowedError');
  return (credential as PublicKeyCredential).toJSON();
}

/** Creates a passkey through the browser prompt; returns the credential to send to the server. */
export async function createPasskey(
  options: PublicKeyCredentialCreationOptionsJSON,
): Promise<RegistrationResponseJSON> {
  const publicKey = PublicKeyCredential.parseCreationOptionsFromJSON(options);
  return credentialJSON(
    await navigator.credentials.create({ publicKey }),
  ) as RegistrationResponseJSON;
}

/** Signs a step-up challenge with a passkey; returns the assertion to send to the server. */
export async function signWithPasskey(
  options: PublicKeyCredentialRequestOptionsJSON,
): Promise<AuthenticationResponseJSON> {
  const publicKey = PublicKeyCredential.parseRequestOptionsFromJSON(options);
  return credentialJSON(
    await navigator.credentials.get({ publicKey }),
  ) as AuthenticationResponseJSON;
}

/** True when the API refused a code or a passkey (wrong, expired, malformed); not when locked. */
export function isRejectedProof(err: unknown): boolean {
  if (!(err instanceof ApiError)) return false;
  const fields = err.problem.fields;
  return err.code === 'mfa_invalid' || Boolean(fields?.code ?? fields?.credential);
}

/** Why a passkey could not be used: outcome of the browser prompt, or refusal by the server. */
export type PasskeyFailure = 'cancelled' | 'duplicate' | 'failed' | 'rejected';

/** Classifies a passkey error; undefined for any other error (shown as an API problem). */
export function passkeyFailure(err: unknown): PasskeyFailure | undefined {
  if (isRejectedProof(err)) return 'rejected';
  if (!(err instanceof DOMException)) return undefined;
  if (err.name === 'NotAllowedError' || err.name === 'AbortError') return 'cancelled';
  return err.name === 'InvalidStateError' ? 'duplicate' : 'failed';
}

/** Six-digit one-time code typed by the user, spaces ignored ("123 456"); undefined if malformed. */
export function otpCode(input: string): string | undefined {
  const code = input.replace(/\s/g, '');
  return /^\d{6}$/.test(code) ? code : undefined;
}

/** Six digits, optionally split by a space. */
export const OTP_INPUT_LENGTH = 7;
