import { createFileRoute } from '@tanstack/react-router';
import { socialMeta } from '../../lib/head';
import { RecruitmentPage } from '../../pages/RecruitmentPage';

export const Route = createFileRoute('/_public/recruitment')({
  head: ({ match }) => {
    const { t, language } = match.context.i18n;
    const title = t('recruitment.metaTitle');
    return {
      meta: [
        { title },
        ...socialMeta({
          title,
          description: t('recruitment.intro'),
          path: match.pathname,
          lang: language,
        }),
      ],
    };
  },
  component: RecruitmentPage,
});
