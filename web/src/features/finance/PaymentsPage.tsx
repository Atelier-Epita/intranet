import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listPayments } from '../../api/financeOps';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { Pagination } from '../../components/Pagination';
import { type TabItem, Tabs, tabPanelProps } from '../../components/Tabs';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { useSites } from '../members/queries';
import { paymentAccess } from './access';
import { SensitiveHint, SiteSelect } from './common';
import { MatchList } from './MatchList';
import { PaymentForm } from './PaymentForm';
import { PaymentTable } from './PaymentTable';
import { financeKeys, PAGE_SIZE } from './queries';

type PaymentTab = 'list' | 'record' | 'match' | 'sumup';

/** Payments of a site: history, manual entry, bank reconciliation and SumUp payouts. */
export function PaymentsPage() {
  const { t } = useTranslation();
  const { can } = useSession();
  const access = paymentAccess(can);
  const sites = useSites();
  const [chosen, setChosen] = useState('');
  const site = chosen || sites.data?.[0]?.id || '';
  const [tab, setTab] = useState<PaymentTab>('list');
  const tabs: TabItem<PaymentTab>[] = [
    { key: 'list' as const, label: t('finance.payments.tabs.list') },
    ...(access.record
      ? [
          { key: 'record' as const, label: t('finance.payments.tabs.record') },
          { key: 'sumup' as const, label: t('finance.payments.tabs.sumup') },
        ]
      : []),
    ...(access.confirm ? [{ key: 'match' as const, label: t('finance.payments.tabs.match') }] : []),
  ];
  return (
    <section aria-labelledby="payments-title">
      <h2 id="payments-title">{t('finance.sections.payments')}</h2>
      <div className="toolbar">
        <SiteSelect value={site} onChange={setChosen} required />
      </div>
      <Tabs
        label={t('finance.sections.payments')}
        tabs={tabs}
        value={tab}
        onChange={setTab}
        idPrefix="payments"
      />
      <div {...tabPanelProps('payments', tab)}>
        {site && tab === 'list' && <PaymentHistory site={site} />}
        {site && tab === 'record' && (
          <>
            <SensitiveHint />
            <PaymentForm key={site} site={site} grouped />
          </>
        )}
        {site && tab === 'sumup' && (
          <>
            <p className="muted">{t('finance.payments.sumupHelp')}</p>
            <SensitiveHint />
            <PaymentForm key={site} site={site} method="sumup" incoming grouped />
          </>
        )}
        {site && tab === 'match' && <MatchList site={site} />}
      </div>
    </section>
  );
}

function PaymentHistory({ site }: { site: string }) {
  const pager = useCursorPagination(site);
  const query = useQuery({
    queryKey: [...financeKeys.list('payments'), site, pager.cursor],
    queryFn: ({ signal }) => listPayments({ site, cursor: pager.cursor, limit: PAGE_SIZE }, signal),
    placeholderData: keepPreviousData,
  });
  return (
    <QueryState query={query} lines={6}>
      {(page) => (
        <>
          <PaymentTable payments={page.items} />
          <Pagination {...pager.props(page.next_cursor)} />
        </>
      )}
    </QueryState>
  );
}
