import { Link } from '@tanstack/react-router';
import { ArrowUpRight } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { EYEBROW, PUBLIC_H2, PUBLIC_WRAP } from '../../layouts/publicStyles';
import { PoleIllustration } from './PoleIllustration';
import { POLES, type Pole } from './poles';

/** Set a local or S3 image URL per pole to replace its drawing. */
const POLE_IMAGES: Partial<Record<Pole, string>> = {};

/** One illustrated sheet per pole: drawing on the left, ruled copy on the right. */
export function PoleSections() {
  const { t } = useTranslation();
  return (
    <section
      id="workshops"
      className={`${PUBLIC_WRAP} scroll-mt-4 pt-8 lg:pt-12`}
      aria-labelledby="workshops-title"
    >
      <div className="pb-8">
        <p className={EYEBROW}>{t('site.polesEyebrow')}</p>
        <h2 id="workshops-title" className={`${PUBLIC_H2} mt-4 max-w-[23ch] sm:text-[2.5rem]`}>
          {t('site.polesTitle')}
        </h2>
      </div>
      {POLES.map((pole, i) => {
        const name = t(`home.poles.${pole}.name`);
        const number = `0${i + 1}`;
        return (
          <section
            key={pole}
            id={`pole-${pole}`}
            className="grid items-center gap-6 border-paper-line border-t py-7 sm:gap-8 md:grid-cols-[0.85fr_1.15fr] lg:gap-16 lg:py-6"
            aria-labelledby={`pole-title-${pole}`}
          >
            <figure className="relative m-0 max-h-66 overflow-hidden border border-paper-line bg-paper-soft md:max-h-none">
              {POLE_IMAGES[pole] ? (
                <img
                  src={POLE_IMAGES[pole]}
                  alt={name}
                  loading="lazy"
                  width={560}
                  height={420}
                  className="block aspect-[4/3] h-auto w-full object-cover"
                />
              ) : (
                <PoleIllustration pole={pole} label={name} />
              )}
              <figcaption className="absolute inset-x-0 bottom-0 flex items-center gap-4 border-paper-line border-t bg-paper px-4 py-3 text-ink-muted text-xs">
                <span className="font-mono text-ink">{number}</span>
                {name}
              </figcaption>
            </figure>
            <div className="border-paper-line border-l pl-4 sm:pl-6 lg:pl-10">
              <p className={`${EYEBROW} font-mono`}>{t('site.poleNumber', { number })}</p>
              <h3
                id={`pole-title-${pole}`}
                className="mt-4 font-bold text-[2.25rem] text-ink leading-none tracking-[-0.035em] lg:text-[2.5rem]"
              >
                {name}
              </h3>
              <p className="mt-4 max-w-[42ch] text-pretty text-ink-muted text-md leading-normal md:mt-6 lg:min-h-[4.5em] lg:text-lg">
                {t(`site.poles.${pole}`)}
              </p>
              <Link
                to="/recruitment"
                className="mt-4 inline-flex items-center gap-3 font-bold text-ink text-sm underline underline-offset-[5px] outline-focus-ring outline-offset-4 hover:decoration-2 focus-visible:outline-3 md:mt-7"
              >
                {t('site.joinPole')} <ArrowUpRight className="size-4" aria-hidden="true" />
              </Link>
            </div>
          </section>
        );
      })}
    </section>
  );
}
