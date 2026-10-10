import { cx } from '@ui/utils/cx';
import type { Lang } from '../lib/cookies';

/** Small decorative flags; the adjacent language name remains the accessible label. */
export function LanguageFlag({ lang, className }: { lang: Lang; className?: string }) {
  return (
    <svg
      viewBox="0 0 60 40"
      aria-hidden="true"
      focusable="false"
      data-language-flag={lang}
      className={cx(
        'block h-3.5 w-5 shrink-0 overflow-hidden rounded-[2px] ring-1 ring-black/10',
        className,
      )}
    >
      {lang === 'fr' ? (
        <>
          <path d="M0 0h20v40H0z" className="fill-flag-fr-blue" />
          <path d="M20 0h20v40H20z" className="fill-white" />
          <path d="M40 0h20v40H40z" className="fill-flag-fr-red" />
        </>
      ) : (
        <g transform="scale(1 1.333333)">
          <path d="M0 0h60v30H0z" className="fill-flag-uk-blue" />
          <path d="m0 0 60 30M60 0 0 30" className="stroke-white" strokeWidth="6" />
          <path
            d="M0 0l30 15h-6L0 3zM60 0 30 15v-3L54 0zM60 30 30 15h6l24 12zM0 30l30-15v3L6 30z"
            className="fill-flag-uk-red"
          />
          <path d="M30 0v30M0 15h60" className="stroke-white" strokeWidth="10" />
          <path d="M30 0v30M0 15h60" className="stroke-flag-uk-red" strokeWidth="6" />
        </g>
      )}
    </svg>
  );
}
