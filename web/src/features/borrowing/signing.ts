import type { SigningSession } from '../../api/borrowingTypes';

/** Origin of the Documenso instance serving a signing session. */
export function signingOrigin(session: SigningSession): string {
  return new URL(session.signing_url).origin;
}

/**
 * URL of the embedded Documenso signing page: options travel base64-encoded in the hash
 * (`btoa(encodeURIComponent(JSON))`, as `@documenso/embed-react` does).
 */
export function embedSigningUrl(session: SigningSession, language: string): string {
  const options = {
    language: language.startsWith('fr') ? 'fr' : 'en',
    allowDocumentRejection: true,
  };
  const hash = btoa(encodeURIComponent(JSON.stringify(options)));
  return `${signingOrigin(session)}/embed/sign/${encodeURIComponent(session.token)}#${hash}`;
}

/** Events posted by the embedded signing page that end the signature. */
export type EmbedOutcome = 'completed' | 'rejected';

/** Outcome carried by a message of the embedded page, if it comes from `origin` and ends signing. */
export function embedOutcome(event: MessageEvent, origin: string): EmbedOutcome | null {
  if (event.origin !== origin || typeof event.data !== 'object' || event.data === null) return null;
  const action = (event.data as { action?: unknown }).action;
  if (action === 'document-completed') return 'completed';
  if (action === 'document-rejected') return 'rejected';
  return null;
}
