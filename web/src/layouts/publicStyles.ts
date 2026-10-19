/** Centered content column of the public pages (same width as the header and footer). */
export const PUBLIC_WRAP =
  'mx-auto w-[min(100%-2.5rem,80rem)] sm:w-[min(100%-3rem,80rem)] lg:w-[min(100%-6rem,80rem)]';

/** Small uppercase label above a title; add `paper-mark` for the yellow drafting mark. */
export const EYEBROW =
  'font-bold text-[0.75rem] text-ink uppercase leading-normal tracking-[0.08em]';

/** Page title of the public pages. */
export const PUBLIC_H1 =
  'max-w-[14ch] text-balance font-bold text-[3rem] text-ink leading-none tracking-[-0.055em] lg:text-[clamp(3rem,5vw,4.5rem)]';

/** Section title of the public pages. */
export const PUBLIC_H2 =
  'text-balance font-bold text-[1.75rem] text-ink leading-[1.1] tracking-[-0.035em] sm:text-[2.25rem]';

/** Lead paragraph under a public title. */
export const LEAD = 'max-w-[38ch] text-pretty text-[1rem] text-ink-muted sm:text-[1.125rem]';

/** Long-form text (legal pages): readable measure and spaced paragraphs. */
export const PROSE =
  'max-w-3xl text-md text-ink-muted [&_h2]:mt-10 [&_h2]:mb-3 [&_h2]:border-paper-line [&_h2]:border-t [&_h2]:pt-6 [&_h2]:font-bold [&_h2]:text-ink [&_h2]:text-xl [&_p]:mb-4 [&_a]:font-bold [&_a]:text-ink [&_a]:underline [&_a]:underline-offset-4';

/** Primary call to action (yellow, dark text in both themes). */
export const CTA_PRIMARY =
  'inline-flex min-h-12 items-center justify-between gap-6 rounded border border-[#222838] bg-brand-500 px-5 py-3.5 text-left font-bold text-[#211e16] text-md outline-focus-ring outline-offset-4 transition-transform hover:-translate-y-0.5 focus-visible:outline-3 motion-reduce:transition-none [&_svg]:size-5 [&_svg]:shrink-0';

/** Secondary call to action: square outline in ink. */
export const CTA_SECONDARY =
  'inline-flex min-h-11 items-center justify-center gap-2 border border-ink px-4 py-2.5 font-bold text-ink text-sm outline-focus-ring outline-offset-4 hover:bg-paper-soft focus-visible:outline-3 [&_svg]:size-4 [&_svg]:shrink-0';

/** Underlined inline action. */
export const TEXT_LINK =
  'inline-flex items-center gap-3 text-ink text-sm underline underline-offset-[5px] outline-focus-ring outline-offset-4 hover:decoration-2 focus-visible:outline-3 [&_svg]:size-5 [&_svg]:shrink-0';

/** Thin rule colour of the paper. */
export const RULE = 'border-paper-line';
