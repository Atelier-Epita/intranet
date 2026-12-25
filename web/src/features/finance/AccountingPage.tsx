import { Button } from '@ui/base/buttons/button';
import { Download01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { listJournal } from '../../api/financeOps';
import type { JournalEntry } from '../../api/financeOpsTypes';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { FilterBar } from '../../components/FilterBar';
import { TextInput } from '../../components/form/fields';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { PageHeader } from '../../components/PageHeader';
import { formatDate } from '../../lib/dates';
import { usePagedList } from '../../lib/usePagedList';
import { useTextDraft, useUrlFilter } from '../../lib/useUrlFilters';
import { FilterSelect } from '../common/FilterSelect';
import { SiteField } from '../common/SiteField';
import { useSites } from '../members/queries';
import { FecExportModal } from './FecExportModal';
import { JournalClosing } from './JournalClosing';
import { currentYear, financeKeys } from './queries';
import { Money } from './ui';

const JOURNAL_CODES = ['VE', 'AC', 'BQ', 'OD'] as const;

/** Journal browser (fiscal year, site, journal) and FEC export (audited). */
export function AccountingPage() {
  const { t, i18n } = useTranslation();
  const sites = useSites();
  const fec = useRouteOverlay('fec');
  const [chosen, setChosen] = useUrlFilter('site');
  const site = chosen || sites.data?.[0]?.id || '';
  const [year, setYear] = useUrlFilter('year', String(currentYear()));
  const [yearText, setYearText] = useTextDraft(year, setYear);
  const [journal, setJournal] = useUrlFilter('journal');
  const validYear = /^\d{4}$/.test(year) ? Number(year) : undefined;
  const ready = Boolean(site && validYear);
  const { query, pagination } = usePagedList(
    financeKeys.list('journal'),
    { site, year: validYear ?? currentYear(), journal },
    listJournal,
    { enabled: ready },
  );
  const columns: Column<JournalEntry>[] = [
    {
      id: 'entry',
      header: t('finance.accounting.entry'),
      isRowHeader: true,
      cell: (e) => (
        <span className="flex flex-col">
          <span className="font-mono">
            {e.journal} {e.number}
          </span>
          <span className="text-tertiary text-xs">{formatDate(e.date, i18n.language)}</span>
        </span>
      ),
    },
    {
      id: 'label',
      header: t('finance.accounting.label'),
      hideBelow: 'md',
      cell: (e) => (
        <span className="block max-w-56 whitespace-normal">
          {e.label}
          {e.piece_ref && <span className="text-tertiary block text-xs">{e.piece_ref}</span>}
        </span>
      ),
    },
    {
      id: 'lines',
      header: t('finance.accounting.lines'),
      className: 'whitespace-normal',
      cell: (e) => (
        <ul className="flex min-w-60 flex-col gap-1 text-xs">
          {e.lines.map((l, i) => (
            // biome-ignore lint/suspicious/noArrayIndexKey: entry lines are ordered
            <li key={i} className="grid grid-cols-[1fr_auto_auto] gap-3">
              <span className="min-w-0 truncate">
                <code>{l.account}</code>
                {l.aux_account && <code className="text-tertiary"> {l.aux_account}</code>}{' '}
                <span className="text-tertiary">{l.account_label ?? l.label ?? l.aux_label}</span>
              </span>
              <span className="text-right tabular-nums" title={t('finance.accounting.debit')}>
                {l.debit_cents ? <Money cents={l.debit_cents} /> : ''}
              </span>
              <span
                className="text-tertiary text-right tabular-nums"
                title={t('finance.accounting.credit')}
              >
                {l.credit_cents ? <Money cents={l.credit_cents} /> : ''}
              </span>
            </li>
          ))}
        </ul>
      ),
    },
  ];
  return (
    <section aria-labelledby="accounting-title" data-ui>
      <PageHeader
        titleId="accounting-title"
        title={t('finance.sections.accounting')}
        actions={
          <Button iconLeading={Download01} size="md" onPress={() => fec.open()}>
            {t('finance.accounting.fecExport')}
          </Button>
        }
      />
      <FilterBar>
        <SiteField value={site} onChange={setChosen} isRequired />
        <TextInput
          label={t('finance.accounting.fiscalYear')}
          inputMode="numeric"
          maxLength={4}
          value={yearText}
          onChange={setYearText}
          error={/^\d{4}$/.test(yearText) ? undefined : 'invalid'}
        />
        <FilterSelect
          label={t('finance.accounting.journal')}
          value={journal}
          onChange={setJournal}
          options={JOURNAL_CODES.map((c) => ({
            id: c,
            label: `${c} — ${t(`finance.accounting.journals.${c}`)}`,
          }))}
        />
      </FilterBar>
      {site && validYear && <JournalClosing site={site} year={validYear} />}
      <DataTable
        label={t('finance.sections.accounting')}
        columns={columns}
        rows={ready ? query.data?.items : []}
        getRowId={(e) => e.id}
        query={ready ? query : undefined}
        empty={<EmptyState compact title={t('finance.accounting.empty')} />}
        pagination={pagination}
      />
      {fec.isOpen && (
        <FecExportModal
          initialSite={site}
          initialYear={validYear ?? currentYear()}
          onClose={fec.close}
        />
      )}
    </section>
  );
}
