import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { exportFec, listJournal } from '../../api/financeOps';
import type { JournalEntry } from '../../api/financeOpsTypes';
import { QueryState } from '../../app/QueryState';
import { Pagination } from '../../components/Pagination';
import { formatDate } from '../../lib/dates';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { useSites } from '../members/queries';
import { DownloadButton, Money, SensitiveHint, SiteSelect } from './common';
import styles from './Finance.module.css';
import { currentYear, financeKeys, PAGE_SIZE } from './queries';

export const JOURNAL_CODES = ['VE', 'AC', 'BQ', 'OD'] as const;

/** Journal browser (fiscal year, site, journal) and FEC export (sensitive, audited). */
export function AccountingPage() {
  const { t } = useTranslation();
  const id = useId();
  const sites = useSites();
  const [chosen, setChosen] = useState('');
  const site = chosen || sites.data?.[0]?.id || '';
  const [year, setYear] = useState(String(currentYear()));
  const [journal, setJournal] = useState('');
  const validYear = /^\d{4}$/.test(year) ? Number(year) : undefined;
  const pager = useCursorPagination(`${site}-${year}-${journal}`);
  const query = useQuery({
    queryKey: [...financeKeys.list('journal'), site, validYear, journal, pager.cursor],
    queryFn: ({ signal }) =>
      listJournal(
        {
          site,
          year: validYear ?? currentYear(),
          journal: journal || undefined,
          cursor: pager.cursor,
          limit: PAGE_SIZE,
        },
        signal,
      ),
    enabled: Boolean(site && validYear),
    placeholderData: keepPreviousData,
  });
  return (
    <section aria-labelledby="accounting-title">
      <h2 id="accounting-title">{t('finance.sections.accounting')}</h2>
      <SensitiveHint />
      <div className="toolbar">
        <SiteSelect value={site} onChange={setChosen} required />
        <div className="field">
          <label htmlFor={`${id}-year`}>{t('finance.accounting.fiscalYear')}</label>
          <input
            id={`${id}-year`}
            className="input"
            inputMode="numeric"
            maxLength={4}
            value={year}
            onChange={(e) => setYear(e.target.value)}
          />
        </div>
        <div className="field">
          <label htmlFor={`${id}-journal`}>{t('finance.accounting.journal')}</label>
          <select
            id={`${id}-journal`}
            className="input"
            value={journal}
            onChange={(e) => setJournal(e.target.value)}
          >
            <option value="">{t('finance.all')}</option>
            {JOURNAL_CODES.map((c) => (
              <option key={c} value={c}>
                {c} — {t(`finance.accounting.journals.${c}`)}
              </option>
            ))}
          </select>
        </div>
      </div>
      <section className="section" aria-labelledby={`${id}-fec`}>
        <h3 id={`${id}-fec`}>{t('finance.accounting.fec')}</h3>
        <p className="muted">{t('finance.accounting.fecNotice')}</p>
        {site && validYear && (
          <DownloadButton
            label={t('finance.accounting.fecDownload', { year: validYear })}
            fetch={() => exportFec(site, validYear)}
          />
        )}
      </section>
      {site && validYear && (
        <QueryState query={query} lines={6}>
          {(page) =>
            page.items.length === 0 ? (
              <p className="muted">{t('finance.accounting.empty')}</p>
            ) : (
              <>
                {page.items.map((e) => (
                  <EntryTable key={e.id} entry={e} />
                ))}
                <Pagination {...pager.props(page.next_cursor)} />
              </>
            )
          }
        </QueryState>
      )}
    </section>
  );
}

function EntryTable({ entry }: { entry: JournalEntry }) {
  const { t, i18n } = useTranslation();
  return (
    <div className="table-wrap">
      <table className="table">
        <caption>
          {entry.journal} {entry.number} — {formatDate(entry.date, i18n.language)} — {entry.label}{' '}
          {entry.piece_ref && <span className="muted">({entry.piece_ref})</span>}
        </caption>
        <thead>
          <tr>
            <th scope="col">{t('finance.accounting.account')}</th>
            <th scope="col">{t('finance.accounting.label')}</th>
            <th scope="col">{t('finance.accounting.debit')}</th>
            <th scope="col">{t('finance.accounting.credit')}</th>
          </tr>
        </thead>
        <tbody>
          {entry.lines.map((l, i) => (
            // biome-ignore lint/suspicious/noArrayIndexKey: entry lines are ordered
            <tr key={i}>
              <td>
                <code>{l.account}</code>
                {l.aux_account && <code className="muted"> {l.aux_account}</code>}{' '}
                <span className="muted hint">{l.account_label}</span>
              </td>
              <td>{l.label ?? l.aux_label}</td>
              <td className={styles.amount}>
                {l.debit_cents ? <Money cents={l.debit_cents} /> : ''}
              </td>
              <td className={styles.amount}>
                {l.credit_cents ? <Money cents={l.credit_cents} /> : ''}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
