import { useQuery } from '@tanstack/react-query';
import { useNavigate } from '@tanstack/react-router';
import { useEffect } from 'react';
import { useTranslation } from 'react-i18next';
import { QueryState } from '../../app/QueryState';
import { PageHeader } from '../../components/PageHeader';
import { labelTarget } from './labelTarget';

/**
 * Target of the label QR codes (`/q/<code>`), e.g. read by the camera app of a phone: opens what
 * the label identifies.
 */
export function QrResolvePage({ code }: { code: string }) {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const query = useQuery({
    queryKey: ['label', code],
    queryFn: ({ signal }) => labelTarget(code, signal),
    retry: false,
    gcTime: 0,
  });
  const href = query.data?.href;

  useEffect(() => {
    if (href) void navigate({ href, replace: true });
  }, [href, navigate]);

  return (
    <section aria-labelledby="qr-title" data-ui>
      <PageHeader titleId="qr-title" title={t('inventory.qr.title', { code })} />
      <QueryState query={query}>
        {() => (
          <p role="status" className="text-tertiary">
            {t('inventory.qr.redirecting')}
          </p>
        )}
      </QueryState>
    </section>
  );
}
