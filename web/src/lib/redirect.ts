/** Only intranet paths are accepted as post-login redirect targets (no open redirect). */
export function safeRedirect(value: unknown): string {
  return typeof value === 'string' && /^\/app(\/|\?|#|$)/.test(value) ? value : '/app';
}
