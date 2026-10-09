import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listPayments } from '../../api/financeOps';
import { useSession } from '../../app/SessionContext';
import { FilterBar } from '../../components/FilterBar';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { PageHeader } from '../../components/PageHeader';
import { type TabItem, Tabs, tabPanelProps } from '../../components/Tabs';
import { useSites } from '../members/queries';
import { paymentAccess } from './access';
import { MatchList } from './MatchList';
import { useSearchParam } from './overlays';
import { PaymentFormModal } from './PaymentFormModal';
import { PaymentTable } from './PaymentTable';
import { financeKeys } from './queries';
import { SiteField } from './ui';
import { usePagedList } from './usePagedList';

type PaymentTab = 'list' | 'match';

/** Payments of a site: history, manual entry, SumUp payouts and bank reconciliation. */
export function PaymentsPage() {
  const { t } = useTranslation();
  const { can } = useSession();
  const access = paymentAccess(can);
  const sites = useSites();
  const record = useRouteOverlay('payment-new');
  const sumup = useRouteOverlay('sumup');
  const [requested, setTab] = useSearchParam('tab');
  const [chosen, setChosen] = useState('');
  const site = chosen || sites.data?.[0]?.id || '';
  const tab: PaymentTab = requested === 'match' && access.confirm ? 'match' : 'list';
  const tabs: TabItem<PaymentTab>[] = [
    { key: 'list', label: t('finance.payments.tabs.list') },
    ...(access.confirm ? [{ key: 'match' as const, label: t('finance.payments.tabs.match') }] : []),
  ];
  return (
    <section aria-labelledby="payments-title" data-ui>
      <PageHeader
        titleId="payments-title"
        title={t('finance.sections.payments')}
        actions={
          access.record && (
            <>
              <Button color="secondary" size="md" onPress={() => sumup.open()}>
                {t('finance.payments.tabs.sumup')}
              </Button>
              <Button iconLeading={Plus} size="md" onPress={() => record.open()}>
                {t('finance.payments.record')}
              </Button>
            </>
          )
        }
      />
      <FilterBar>
        <SiteField value={site} onChange={setChosen} isRequired />
      </FilterBar>
      {tabs.length > 1 && (
        <Tabs
          label={t('finance.sections.payments')}
          tabs={tabs}
          value={tab}
          onChange={(key) => setTab(key === 'list' ? undefined : key)}
          idPrefix="payments"
        />
      )}
      <div {...tabPanelProps('payments', tab)} className="outline-hidden">
        {site && tab === 'list' && <PaymentHistory site={site} />}
        {site && tab === 'match' && <MatchList site={site} />}
      </div>
      {access.record && site && record.isOpen && (
        <PaymentFormModal key={site} site={site} grouped onClose={record.close} />
      )}
      {access.record && site && sumup.isOpen && (
        <PaymentFormModal
          key={site}
          site={site}
          method="sumup"
          incoming
          grouped
          title={t('finance.payments.tabs.sumup')}
          description={t('finance.payments.sumupHelp')}
          onClose={sumup.close}
        />
      )}
    </section>
  );
}

function PaymentHistory({ site }: { site: string }) {
  const { query, pagination } = usePagedList(financeKeys.list('payments'), { site }, listPayments);
  return <PaymentTable query={query} pagination={pagination} />;
}
