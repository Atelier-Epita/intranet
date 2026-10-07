import { useQuery } from '@tanstack/react-query';
import { useNavigate } from '@tanstack/react-router';
import { useEffect } from 'react';
import { useTranslation } from 'react-i18next';
import { resolveCode } from '../../api/inventory';
import { QueryState } from '../../app/QueryState';
import { getBorrowingContext } from '../../lib/borrowingContext';

/**
 * Target of the label QR codes (`/q/<code>`): resolves the short code, then opens the ongoing
 * borrowing action of this tab with the item, or the item page.
 */
export function QrResolvePage({ code }: { code: string }) {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const query = useQuery({
    queryKey: ['inventory', 'resolve', code],
    queryFn: ({ signal }) => resolveCode(code, signal),
    retry: false,
    gcTime: 0,
  });
  const itemId = query.data?.id;

  useEffect(() => {
    if (!itemId) return;
    const context = getBorrowingContext();
    if (context) {
      void navigate({ href: `${context}?ajout=${encodeURIComponent(itemId)}`, replace: true });
    } else {
      void navigate({ to: '/app/inventaire/$itemId', params: { itemId }, replace: true });
    }
  }, [itemId, navigate]);

  return (
    <section aria-labelledby="qr-title">
      <h1 id="qr-title">{t('inventory.qr.title', { code })}</h1>
      <QueryState query={query}>
        {() => <p role="status">{t('inventory.qr.redirecting')}</p>}
      </QueryState>
    </section>
  );
}
