import { Link } from '@tanstack/react-router';
import { ArrowUpRight } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';

export function RecruitmentCallout() {
  const { t } = useTranslation();
  return (
    <section className="kit-recruitment-callout design-wrap">
      <div>
        <p className="design-eyebrow">{t('kit.recruitmentEyebrow')}</p>
        <h2>{t('kit.recruitmentTitle')}</h2>
        <p>{t('kit.recruitmentLead')}</p>
      </div>
      <Link to="/recruitment" className="design-button">
        {t('kit.join')} <ArrowUpRight aria-hidden="true" />
      </Link>
    </section>
  );
}
