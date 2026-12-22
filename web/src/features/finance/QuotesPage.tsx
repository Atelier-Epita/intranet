import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listQuotes } from '../../api/finance';
import { type DocumentFilters, QUOTE_STATUSES } from '../../api/financeTypes';
import { useSession } from '../../app/SessionContext';
import { Permissions } from '../../lib/permissions';
import { usePagedList } from '../../lib/usePagedList';
import { useSearchText } from '../../lib/useSearchText';
import { quoteColumns } from './columns';
import { DocFilters } from './DocFilters';
import { DocumentEditorModal } from './DocumentEditorModal';
import { DocumentListPage } from './DocumentListPage';
import { QuotePanel } from './QuotePanel';
import { financeKeys } from './queries';

/** Quotes visible to the caller, filtered by search, status, site, customer and project. */
export function QuotesPage() {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const search = useSearchText();
  const [filters, setFilters] = useState<DocumentFilters>({});
  const list = usePagedList(financeKeys.list('quotes'), { ...filters, q: search.q }, listQuotes);
  return (
    <DocumentListPage
      kind="quote"
      canCreate={can(Permissions.quoteCreate)}
      filters={
        <DocFilters
          kind="quote"
          statuses={QUOTE_STATUSES}
          search={search}
          value={filters}
          onChange={setFilters}
          count={list.query.data?.items.length}
        />
      }
      columns={quoteColumns(t, i18n.language)}
      list={list}
      panel={<QuotePanel />}
      editor={(props) => <DocumentEditorModal kind="quote" {...props} />}
    />
  );
}
