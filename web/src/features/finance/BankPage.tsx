import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useSession } from '../../app/SessionContext';
import { Permissions } from '../../lib/permissions';
import { BankConnectionForm } from './BankConnectionForm';
import { BankConnections } from './BankConnections';
import { BankAccounts, BankTransactions } from './BankTransactions';
import { SensitiveHint, SiteSelect } from './common';

export interface BankPageProps {
  /** Outcome of a consent flow (`/app/finances/banque/retour`). */
  consent?: 'ok' | 'error';
  /** Error code of a failed consent. */
  reason?: string;
}

/** Bank connections, accounts and transactions (read-only synchronisation). */
export function BankPage({ consent, reason }: BankPageProps = {}) {
  const { t } = useTranslation();
  const { can } = useSession();
  const [site, setSite] = useState('');
  const [adding, setAdding] = useState(false);
  const manage = can(Permissions.accountManage);
  const read = can(Permissions.accountRead);
  return (
    <section aria-labelledby="bank-title">
      <div className="page-header">
        <h2 id="bank-title">{t('finance.sections.bank')}</h2>
        {manage && !adding && (
          <button type="button" className="button button-primary" onClick={() => setAdding(true)}>
            {t('finance.bank.newConnection')}
          </button>
        )}
      </div>
      {consent === 'ok' && (
        <p role="status" className="success">
          {t('finance.bank.consentOk')}
        </p>
      )}
      {consent === 'error' && (
        <div role="alert" className="alert">
          <p>
            {t('finance.bank.consentFailed')}{' '}
            {reason &&
              t(`problem.${reason}` as 'problem.generic', { defaultValue: t('problem.generic') })}
          </p>
        </div>
      )}
      <SensitiveHint />
      {adding && <BankConnectionForm onDone={() => setAdding(false)} />}
      <div className="toolbar">
        <SiteSelect value={site} onChange={setSite} emptyLabel={t('finance.all')} />
      </div>
      <h3>{t('finance.bank.connections')}</h3>
      <BankConnections site={site} manage={manage} />
      {read && (
        <>
          <h3>{t('finance.bank.accounts')}</h3>
          <BankAccounts site={site} />
          <h3>{t('finance.bank.transactions')}</h3>
          <BankTransactions site={site} />
        </>
      )}
    </section>
  );
}
