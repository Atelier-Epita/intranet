/**
 * `X-Forwarded-For` of the API calls made while rendering a page: the chain received, unchanged,
 * then the address of the peer, like any proxy. The gateway decides which hops it trusts.
 */
export function forwardedFor(request: Request & { ip?: string }): string | undefined {
  const peer = request.ip?.replace(/^::ffff:/i, '');
  if (!peer) return undefined;
  const chain = request.headers.get('x-forwarded-for');
  return chain ? `${chain}, ${peer}` : peer;
}
