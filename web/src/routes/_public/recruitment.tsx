import { createFileRoute } from '@tanstack/react-router';
import { RecruitmentPage } from '../../pages/RecruitmentPage';

export const Route = createFileRoute('/_public/recruitment')({
  head: ({ match }) => ({
    meta: [
      { title: match.context.i18n.t('recruitment.metaTitle') },
      { name: 'description', content: match.context.i18n.t('recruitment.intro') },
    ],
  }),
  component: RecruitmentPage,
});
