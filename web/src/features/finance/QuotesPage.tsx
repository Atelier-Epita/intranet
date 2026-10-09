import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listQuotes } from '../../api/finance';
import { type DocumentFilters, QUOTE_STATUSES } from '../../api/financeTypes';
import { useSession } from '../../app/SessionContext';
import { DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { PageHeader } from '../../components/PageHeader';
import { Permissions } from '../../lib/permissions';
import { quoteColumns } from './columns';
import { DocFilters } from './DocFilters';
import { DocumentEditorModal } from './DocumentEditorModal';
import { NEW, useEditorModal, useFinancePanel } from './overlays';
import { QuotePanel } from './QuotePanel';
import { financeKeys } from './queries';
import { usePagedList } from './usePagedList';

/** Quotes visible to the caller, filtered by search, status, site, customer and project. */
export function QuotesPage() {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const panel = useFinancePanel('quote');
  const editor = useEditorModal('quote-edit');
  const [filters, setFilters] = useState<DocumentFilters>({});
  const { query, pagination } = usePagedList(financeKeys.list('quotes'), filters, listQuotes);
  return (
    <section aria-labelledby="quotes-title" data-ui>
      <PageHeader
        titleId="quotes-title"
        title={t('finance.sections.quotes')}
        actions={
          can(Permissions.quoteCreate) && (
            <Button iconLeading={Plus} size="md" onPress={() => editor.open({ doc: NEW })}>
              {t('finance.quotes.new')}
            </Button>
          )
        }
      />
      <DocFilters
        kind="quote"
        statuses={QUOTE_STATUSES}
        value={filters}
        onChange={setFilters}
        count={query.data?.items.length}
      />
      <DataTable
        label={t('finance.sections.quotes')}
        columns={quoteColumns(t, i18n.language)}
        rows={query.data?.items}
        getRowId={(q) => q.id}
        isLoading={query.isPending}
        error={query.error}
        onRetry={() => query.refetch()}
        empty={<EmptyState compact title={t('finance.quotes.empty')} />}
        onRowAction={(q) => panel.open({ id: q.id })}
        pagination={pagination}
      />
      <QuotePanel />
      {editor.isOpen && editor.id && (
        <DocumentEditorModal
          key={editor.id}
          kind="quote"
          id={editor.id === NEW ? undefined : editor.id}
          onClose={editor.close}
          onCreated={(doc) =>
            panel.open({ id: doc.id, modal: undefined, doc: undefined }, { replace: true })
          }
        />
      )}
    </section>
  );
}
