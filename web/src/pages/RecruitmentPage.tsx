import { Link } from '@tanstack/react-router';
import { ArrowUpRight, Mail01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { useRouteOverlay } from '../components/overlay/useRouteOverlay';
import { CTA_PRIMARY, EYEBROW, PUBLIC_H1, PUBLIC_WRAP } from '../layouts/publicStyles';

const LINK =
  'inline-flex min-h-11 items-center gap-2 font-bold text-ink underline underline-offset-4 outline-focus-ring focus-visible:outline-2';

/** Journey of a newcomer: discover, find a place, drop by. */
const STEPS = ['together', 'place', 'next'] as const;

/** Short recruitment page. Its editable copy lives in recruitment.fr/en.json. */
export function RecruitmentPage() {
  const { t } = useTranslation();
  const contact = useRouteOverlay('contact');
  return (
    <div className={`${PUBLIC_WRAP} py-8 lg:py-10`} data-ui>
      <section className="max-w-[47.5rem]">
        <p className={`${EYEBROW} paper-mark text-ink-muted`}>{t('recruitment.eyebrow')}</p>
        <h1 className={`${PUBLIC_H1} my-5`}>{t('recruitment.title')}</h1>
        <p className="max-w-[56ch] text-pretty text-ink-muted text-lg">{t('recruitment.intro')}</p>
        <p className="mt-4 inline-block border-brand-500 border-l-4 pl-3 text-ink text-sm">
          {t('recruitment.places')}
        </p>
      </section>
      <ol aria-label={t('recruitment.stepsLabel')} className="mt-10 grid md:grid-cols-3">
        {STEPS.map((key, index) => (
          <li
            key={key}
            className="relative border-paper-line pb-8 max-md:border-l-2 max-md:pl-8 md:border-t-2 md:pt-8 md:pr-8 md:pb-0"
          >
            <span
              aria-hidden="true"
              className="absolute flex size-9 items-center justify-center rounded-full bg-brand-500 font-bold font-mono text-neutral-950 text-sm max-md:top-0 max-md:-left-[1.2rem] md:-top-[1.2rem] md:left-0"
            >
              {index + 1}
            </span>
            <h2 className="mb-3 font-bold text-2xl text-ink leading-tight">
              {t(`recruitment.${key}Title`)}
            </h2>
            <p className="max-w-[44ch] text-ink-muted">{t(`recruitment.${key}Body`)}</p>
            {key === 'place' && (
              <button
                type="button"
                className={`${CTA_PRIMARY} mt-5`}
                onClick={() => contact.open()}
              >
                {t('recruitment.writeAction')} <Mail01 aria-hidden="true" />
              </button>
            )}
            {key === 'next' && (
              <Link to="/events" className={`${LINK} mt-5`}>
                {t('recruitment.nextAction')} <ArrowUpRight aria-hidden="true" />
              </Link>
            )}
          </li>
        ))}
      </ol>
    </div>
  );
}
