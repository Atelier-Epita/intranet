import { createFileRoute } from '@tanstack/react-router';
import { pageHead } from '../../lib/head';
import { RecruitmentPage } from '../../pages/RecruitmentPage';

export const Route = createFileRoute('/_public/recruitment')({
  head: pageHead('recruitment', (t) => t('recruitment.intro')),
  component: RecruitmentPage,
});
