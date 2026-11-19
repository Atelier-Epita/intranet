import { createFileRoute } from '@tanstack/react-router';
import { DesignLab } from '../pages/designs/DesignLab';
import styles from '../pages/designs/designs.css?url';
import { CONCEPTS, type Concept } from '../pages/designs/shared';

export const Route = createFileRoute('/designs')({
  validateSearch: (search: Record<string, unknown>): { concept: Concept } => ({
    concept: CONCEPTS.includes(search.concept as Concept) ? (search.concept as Concept) : 'kit',
  }),
  head: ({ match }) => ({
    meta: [
      { title: `${match.context.i18n.t('designs.title')} · L'Atelier` },
      { name: 'robots', content: 'noindex, nofollow' },
    ],
    links: [{ rel: 'stylesheet', href: styles }],
  }),
  component: () => <DesignLab concept={Route.useSearch().concept} />,
});
