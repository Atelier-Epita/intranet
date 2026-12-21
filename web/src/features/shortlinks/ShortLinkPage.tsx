import { useQuery } from '@tanstack/react-query';
import { useNavigate } from '@tanstack/react-router';
import { Link01 } from '@untitledui/icons';
import { useEffect } from 'react';
import { useTranslation } from 'react-i18next';
import { ApiError } from '../../api/client';
import { getShortLink } from '../../api/shortlinks';
import { QueryState } from '../../app/QueryState';
import { EmptyState } from '../../components/EmptyState';
import { PageHeader } from '../../components/PageHeader';
import { safeRedirect } from '../../lib/redirect';

/** Target of a short link (`/s/<id>`): resolves it, then opens the shared page in place. */
export function ShortLinkPage({ id }: { id: string }) {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const query = useQuery({
    queryKey: ['shortlinks', id],
    queryFn: ({ signal }) => getShortLink(id, signal),
    retry: false,
    gcTime: 0,
  });
  const path = query.data?.path;

  useEffect(() => {
    // The API only stores intranet paths; checked again so a link can never leave the site.
    if (path) void navigate({ href: safeRedirect(path), replace: true });
  }, [path, navigate]);

  const gone = query.error instanceof ApiError && query.error.status === 404;
  return (
    <section aria-labelledby="share-title" data-ui>
      <PageHeader titleId="share-title" title={t('share.title')} />
      {gone ? (
        <EmptyState
          icon={Link01}
          title={t('share.notFound')}
          description={t('share.notFoundHint')}
        />
      ) : (
        <QueryState query={query}>
          {() => (
            <p role="status" className="text-tertiary">
              {t('share.redirecting')}
            </p>
          )}
        </QueryState>
      )}
    </section>
  );
}
