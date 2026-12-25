const nonces = new WeakMap<Request, string>();

/** Marks the scripts rendered for a request; `secureHtml` turns the mark into hashes. */
export function assignNonce(request: Request): string {
  const nonce = crypto.randomUUID();
  nonces.set(request, nonce);
  return nonce;
}

export const nonceOf = (request: Request): string | undefined => nonces.get(request);
