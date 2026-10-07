import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listAccounts, listTransactions, type TransactionFilters } from '../../api/bank';
import { QueryState } from '../../app/QueryState';
import { Pagination } from '../../components/Pagination';
import { formatDate, formatDateTime } from '../../lib/dates';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { Money } from './common';
import styles from './Finance.module.css';
import { bankKeys, PAGE_SIZE } from './queries';

/** Accounts of the readable sites (masked IBAN, balance snapshot). */
export function BankAccounts({ site }: { site: string }) {
  const { t, i18n } = useTranslation();
  const query = useQuery({
    queryKey: [...bankKeys.list('accounts'), site],
    queryFn: ({ signal }) => listAccounts({ site: site || undefined, limit: 100 }, signal),
  });
  return (
    <QueryState query={query} lines={3}>
      {(page) =>
        page.items.length === 0 ? (
          <p className="muted">{t('finance.bank.noAccount')}</p>
        ) : (
          <div className="table-wrap">
            <table className="table">
              <thead>
                <tr>
                  <th scope="col">{t('finance.bank.account')}</th>
                  <th scope="col">{t('finance.bank.iban')}</th>
                  <th scope="col">{t('finance.bank.balance')}</th>
                  <th scope="col">{t('finance.bank.lastSyncCol')}</th>
                </tr>
              </thead>
              <tbody>
                {page.items.map((a) => (
                  <tr key={a.id}>
                    <td>
                      {a.name}{' '}
                      {a.status === 'disconnected' && (
                        <span className="badge">{t('finance.bank.disconnected')}</span>
                      )}
                    </td>
                    <td>
                      <code aria-hidden="true">{a.iban_masked ?? '—'}</code>
                      <span className="visually-hidden">
                        {t('finance.bank.ibanMasked', { iban: a.iban_masked ?? '' })}
                      </span>
                    </td>
                    <td className={styles.amount}>
                      {a.balance ? <Money cents={a.balance.amount_cents} /> : '—'}
                    </td>
                    <td>{a.last_sync_at ? formatDateTime(a.last_sync_at, i18n.language) : '—'}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )
      }
    </QueryState>
  );
}

/** Booked transactions, newest first, filtered by account, dates and direction. */
export function BankTransactions({ site }: { site: string }) {
  const { t, i18n } = useTranslation();
  const id = useId();
  const [filters, setFilters] = useState<TransactionFilters>({});
  const accounts = useQuery({
    queryKey: [...bankKeys.list('accounts'), site],
    queryFn: ({ signal }) => listAccounts({ site: site || undefined, limit: 100 }, signal),
  });
  const all = { ...filters, site: site || undefined };
  const pager = useCursorPagination(JSON.stringify(all));
  const query = useQuery({
    queryKey: [...bankKeys.list('transactions'), all, pager.cursor],
    queryFn: ({ signal }) =>
      listTransactions({ ...all, cursor: pager.cursor, limit: PAGE_SIZE }, signal),
    placeholderData: keepPreviousData,
  });
  const set = (patch: TransactionFilters) => setFilters({ ...filters, ...patch });
  return (
    <>
      <div className="toolbar">
        <div className="field">
          <label htmlFor={`${id}-account`}>{t('finance.bank.account')}</label>
          <select
            id={`${id}-account`}
            className="input"
            value={filters.account ?? ''}
            onChange={(e) => set({ account: e.target.value || undefined })}
          >
            <option value="">{t('finance.all')}</option>
            {accounts.data?.items.map((a) => (
              <option key={a.id} value={a.id}>
                {a.name} {a.iban_masked}
              </option>
            ))}
          </select>
        </div>
        {(['from', 'to'] as const).map((k) => (
          <div className="field" key={k}>
            <label htmlFor={`${id}-${k}`}>{t(`finance.bank.${k}`)}</label>
            <input
              id={`${id}-${k}`}
              type="date"
              className="input"
              value={filters[k] ?? ''}
              onChange={(e) => set({ [k]: e.target.value || undefined })}
            />
          </div>
        ))}
        <div className="field">
          <label htmlFor={`${id}-dir`}>{t('finance.payments.direction')}</label>
          <select
            id={`${id}-dir`}
            className="input"
            value={filters.direction ?? ''}
            onChange={(e) =>
              set({ direction: (e.target.value || undefined) as TransactionFilters['direction'] })
            }
          >
            <option value="">{t('finance.all')}</option>
            <option value="credit">{t('finance.bank.credit')}</option>
            <option value="debit">{t('finance.bank.debit')}</option>
          </select>
        </div>
      </div>
      <QueryState query={query} lines={6}>
        {(page) =>
          page.items.length === 0 ? (
            <p className="muted">{t('finance.payments.noTransactions')}</p>
          ) : (
            <>
              <div className="table-wrap">
                <table className="table">
                  <thead>
                    <tr>
                      <th scope="col">{t('finance.fields.date')}</th>
                      <th scope="col">{t('finance.bank.counterparty')}</th>
                      <th scope="col">{t('finance.bank.remittance')}</th>
                      <th scope="col">{t('finance.fields.amount')}</th>
                    </tr>
                  </thead>
                  <tbody>
                    {page.items.map((tx) => (
                      <tr key={tx.id}>
                        <td>{formatDate(tx.booking_date, i18n.language)}</td>
                        <td>{tx.counterparty || '—'}</td>
                        <td>{tx.remittance || '—'}</td>
                        <td className={styles.amount}>
                          <Money cents={tx.amount_cents} />
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
              <Pagination {...pager.props(page.next_cursor)} />
            </>
          )
        }
      </QueryState>
    </>
  );
}
