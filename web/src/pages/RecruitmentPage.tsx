import { Link } from '@tanstack/react-router';
import { ArrowUpRight } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { CTA_PRIMARY, EYEBROW, PUBLIC_H1, PUBLIC_WRAP } from '../layouts/publicStyles';

const NOTES = [
  ['01', 'together'],
  ['02', 'place'],
] as const;

/** Short recruitment page. Its editable copy lives in recruitment.fr/en.json. */
export function RecruitmentPage() {
  const { t } = useTranslation();
  return (
    <div className={`${PUBLIC_WRAP} py-8 lg:py-12`} data-ui>
      <div className="max-w-[65rem]">
        <section className="max-w-[47.5rem]">
          <p className={`${EYEBROW} paper-mark text-ink-muted`}>{t('recruitment.eyebrow')}</p>
          <h1 className={`${PUBLIC_H1} my-6 lg:text-[clamp(3rem,6vw,5rem)]`}>
            {t('recruitment.title')}
          </h1>
          <p className="max-w-[56ch] text-pretty text-ink-muted text-lg sm:text-xl">
            {t('recruitment.intro')}
          </p>
          <span className="mt-6 inline-block border-brand-500 border-l-4 pl-3 text-ink text-sm">
            {t('recruitment.places')}
          </span>
        </section>
        <div className="mt-8 grid gap-8 border-paper-line border-y py-8 md:mt-10 md:grid-cols-2 md:gap-12 md:py-10">
          {NOTES.map(([number, key]) => (
            <section key={key}>
              <span className={EYEBROW}>{number}</span>
              <h2 className="mt-4 mb-3 font-bold text-[1.75rem] text-ink leading-tight">
                {t(`recruitment.${key}Title`)}
              </h2>
              <p className="max-w-[44ch] text-ink-muted">{t(`recruitment.${key}Body`)}</p>
            </section>
          ))}
        </div>
        <section className="flex flex-col items-start justify-between gap-6 pt-8 md:flex-row md:items-center md:gap-10 md:pt-10">
          <div>
            <p className={EYEBROW}>{t('recruitment.nextEyebrow')}</p>
            <h2 className="mt-3 font-bold text-[2rem] text-ink leading-tight">
              {t('recruitment.nextTitle')}
            </h2>
            <p className="mt-4 max-w-[54ch] text-ink-muted">{t('recruitment.nextBody')}</p>
          </div>
          <Link to="/events" className={`${CTA_PRIMARY} shrink-0`}>
            {t('recruitment.nextAction')} <ArrowUpRight aria-hidden="true" />
          </Link>
        </section>
      </div>
    </div>
  );
}
