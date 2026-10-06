import { createFileRoute, Outlet } from '@tanstack/react-router';
import { getPublicSettings } from '../api/public';
import styles from '../layouts/Public.module.css';
import { PublicFooter } from '../layouts/PublicFooter';
import { PublicHeader } from '../layouts/PublicHeader';
import { loaderSignal } from '../lib/loaderSignal';

/** Cache policy of public SSR pages; they vary on the `lang` / `theme` cookies. */
const PUBLIC_CACHE_HEADERS = {
  'Cache-Control': 'public, max-age=60, stale-while-revalidate=300',
  Vary: 'Cookie',
};

export const Route = createFileRoute('/_public')({
  headers: () => PUBLIC_CACHE_HEADERS,
  staleTime: 5 * 60_000,
  loader: async ({ abortController }) => {
    try {
      return { settings: await getPublicSettings(loaderSignal(abortController)) };
    } catch {
      return { settings: null };
    }
  },
  component: PublicLayout,
});

function PublicLayout() {
  const { settings } = Route.useLoaderData();
  return (
    <div className={styles.layout}>
      <PublicHeader />
      <main id="main" tabIndex={-1} className={styles.main}>
        <Outlet />
      </main>
      <PublicFooter settings={settings} />
    </div>
  );
}
