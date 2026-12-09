import { useQuery } from '@tanstack/react-query';
import { useNavigate } from '@tanstack/react-router';
import { useEffect } from 'react';
import { useTranslation } from 'react-i18next';
import { resolveCode } from '../../api/inventory';
import { getItemByCode } from '../../api/salesProduction';
import { QueryState } from '../../app/QueryState';
import { PageHeader } from '../../components/PageHeader';
import { getBorrowingContext, withAddedItem } from '../../lib/borrowingContext';
import { itemPanelSearch } from './queries';

/**
 * Target of the label QR codes (`/q/<code>`): resolves the short code, then opens the ongoing
 * borrowing action of this tab with the item, or the item slide-out of the inventory.
 */
export function QrResolvePage({ code }: { code: string }) {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const production = /^p-/i.test(code);
  const query = useQuery({
    queryKey: [production ? 'sales' : 'inventory', 'resolve', code],
    queryFn: ({ signal }): Promise<{ id: string }> =>
      production ? getItemByCode(code, signal) : resolveCode(code, signal),
    retry: false,
    gcTime: 0,
  });
  const itemId = query.data?.id;

  useEffect(() => {
    if (!itemId) return;
    if (production) {
      void navigate({
        to: '/app/sales/production',
        search: { panel: 'item', id: itemId },
        replace: true,
      });
      return;
    }
    const context = getBorrowingContext();
    if (context) void navigate({ href: withAddedItem(context, itemId), replace: true });
    else void navigate({ to: '/app/inventory', search: itemPanelSearch(itemId), replace: true });
  }, [itemId, production, navigate]);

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
