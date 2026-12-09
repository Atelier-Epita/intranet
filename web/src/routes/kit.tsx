import { createFileRoute, notFound } from '@tanstack/react-router';
import { KitPage } from '../features/kit/KitPage';

/** Component reference, available in development only. */
export const Route = createFileRoute('/kit')({
  ssr: false,
  beforeLoad: () => {
    if (!import.meta.env.DEV) throw notFound();
  },
  head: () => ({ meta: [{ name: 'robots', content: 'noindex' }] }),
  component: KitPage,
});
