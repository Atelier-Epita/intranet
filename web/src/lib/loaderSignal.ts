/** Upper bound for SSR data fetching so a slow API never blocks public pages. */
export const LOADER_TIMEOUT_MS = 3000;

/** Combines the router abort signal with a timeout. */
export function loaderSignal(
  controller: AbortController,
  timeoutMs = LOADER_TIMEOUT_MS,
): AbortSignal {
  return AbortSignal.any([controller.signal, AbortSignal.timeout(timeoutMs)]);
}
