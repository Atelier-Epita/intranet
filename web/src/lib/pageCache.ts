/** Cache policy of public SSR pages; they vary on the `lang` / `theme` cookies. */
const PUBLIC = {
  'Cache-Control': 'public, max-age=60, stale-while-revalidate=300',
  Vary: 'Cookie',
};

/** A page rendered without its data must not be served to the next visitors. */
export const NO_STORE = { 'Cache-Control': 'no-store' };

/** Cache headers of a public page, `complete` when all its data was loaded. */
export const publicCache = (complete: boolean) => (complete ? PUBLIC : NO_STORE);
