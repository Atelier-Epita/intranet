import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { useSession } from '../../app/SessionContext';
import { FilterBar } from '../../components/FilterBar';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { PageHeader } from '../../components/PageHeader';
import { SensitiveNotice } from '../../components/SensitiveNotice';
import { Permissions } from '../../lib/permissions';
import { useUrlFilter } from '../../lib/useUrlFilters';
import { SiteField } from '../common/SiteField';
import { BankConnectionModal } from './BankConnectionModal';
import { BankConnections } from './BankConnections';
import { BankAccounts, BankTransactions } from './BankTransactions';
import { Callout, PanelSection } from './ui';

export interface BankPageProps {
  /** Outcome of a consent flow (`/app/finance/bank/callback`). */
  consent?: 'ok' | 'error';
  /** Error code of a failed consent. */
  reason?: string;
}

/** Bank connections, accounts and transactions (read-only synchronisation). */
export function BankPage({ consent, reason }: BankPageProps = {}) {
  const { t } = useTranslation();
  const { can } = useSession();
  const connect = useRouteOverlay('bank-connect');
  const [site, setSite] = useUrlFilter('site');
  const manage = can(Permissions.accountManage);
  const read = can(Permissions.accountRead);
  return (
    <section aria-labelledby="bank-title" className="flex flex-col gap-6" data-ui>
      <PageHeader
        className="mb-0"
        titleId="bank-title"
        title={t('finance.sections.bank')}
        actions={
          manage && (
            <Button iconLeading={Plus} size="md" onPress={() => connect.open()}>
              {t('finance.bank.newConnection')}
            </Button>
          )
        }
      />
      {consent === 'ok' && (
        <div role="status">
          <Callout tone="success">{t('finance.bank.consentOk')}</Callout>
        </div>
      )}
      {consent === 'error' && (
        <div role="alert">
          <Callout tone="error">
            {t('finance.bank.consentFailed')}{' '}
            {reason &&
              t(`problem.${reason}` as 'problem.generic', { defaultValue: t('problem.generic') })}
          </Callout>
        </div>
      )}
      {manage && <SensitiveNotice />}
      <FilterBar className="mb-0">
        <SiteField value={site} onChange={setSite} allowAll={t('ui.filters.allSites')} />
      </FilterBar>
      <PanelSection level="h2" title={t('finance.bank.connections')}>
        <BankConnections site={site} manage={manage} />
      </PanelSection>
      {read && (
        <>
          <PanelSection level="h2" title={t('finance.bank.accounts')}>
            <BankAccounts site={site} />
          </PanelSection>
          <PanelSection level="h2" title={t('finance.bank.transactions')}>
            <BankTransactions site={site} />
          </PanelSection>
        </>
      )}
      {manage && connect.isOpen && <BankConnectionModal onClose={connect.close} />}
    </section>
  );
}
