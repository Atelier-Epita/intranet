import { Tool02 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { EmptyState } from './EmptyState';
import { PageHeader } from './PageHeader';

/** Placeholder page for modules not implemented yet. */
export function ComingSoon({ title }: { title: string }) {
  const { t } = useTranslation();
  return (
    <section aria-labelledby="page-title" data-ui>
      <PageHeader title={title} titleId="page-title" />
      <div className="rounded-xl bg-primary ring-1 ring-secondary">
        <EmptyState
          icon={Tool02}
          title={t('app.comingSoonTitle')}
          description={t('app.comingSoonBody')}
        />
      </div>
    </section>
  );
}
