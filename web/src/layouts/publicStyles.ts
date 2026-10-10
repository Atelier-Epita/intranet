/** Centered content column of the public pages (same width as the header and footer). */
export const PUBLIC_WRAP = 'mx-auto w-full max-w-container px-4 sm:px-6 lg:px-8';

/** Page title of the public pages. */
export const PUBLIC_H1 = 'font-semibold text-display-sm text-primary sm:text-display-md';

/** Section title of the public pages. */
export const PUBLIC_H2 = 'font-semibold text-display-xs text-primary';

/** Long-form text (legal pages): readable measure and spaced paragraphs. */
export const PROSE =
  'max-w-3xl text-md text-secondary [&_h2]:mt-10 [&_h2]:mb-3 [&_h2]:font-semibold [&_h2]:text-primary [&_h2]:text-xl [&_p]:mb-4 [&_a]:font-semibold [&_a]:text-brand-secondary [&_a]:underline [&_a]:underline-offset-4';

/** Primary call to action link (yellow, black text). */
export const CTA_PRIMARY =
  'inline-flex min-h-11 items-center justify-center gap-2 rounded-lg bg-brand-500 px-5 font-semibold text-black text-md shadow-xs outline-focus-ring outline-offset-2 hover:bg-brand-400 focus-visible:outline-2';

/** Secondary call to action link. */
export const CTA_SECONDARY =
  'inline-flex min-h-11 items-center justify-center rounded-lg bg-primary px-5 font-semibold text-md text-secondary shadow-xs outline-focus-ring outline-offset-2 ring-1 ring-primary ring-inset hover:bg-primary_hover focus-visible:outline-2';
