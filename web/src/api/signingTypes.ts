/** What a signer needs to sign in Documenso; `token` is their secret. */
export interface SigningSession {
  token: string;
  signing_url: string;
  /** PNG data URL of `signing_url`. */
  qr: string;
}
