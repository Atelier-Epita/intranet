import { useNavigate } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import { listInvoices, listQuotes } from '../../api/finance';
import { listPurchases } from '../../api/financeOps';
import type { Page, PageParams } from '../../api/types';
import { useSession } from '../../app/SessionContext';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { Permissions } from '../../lib/permissions';
import { invoiceColumns, purchaseColumns, quoteColumns } from './columns';
import { financeKeys } from './queries';
import { PanelSection } from './ui';
import { usePagedList } from './usePagedList';

const LIMIT = 10;

/** Quotes, invoices and purchase requests of a project (project-scoped permissions). */
export function ProjectTreasuryTab({ projectId }: { projectId: string }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const lang = i18n.language;
  return (
    <div className="flex flex-col gap-6" data-ui>
      {can(Permissions.quoteRead) && (
        <ProjectList
          kind="quotes"
          title={t('finance.sections.quotes')}
          empty={t('finance.quotes.empty')}
          projectId={projectId}
          columns={quoteColumns(t, lang)}
          fetch={(p, s) => listQuotes({ project: projectId, ...p }, s)}
          to={{ to: '/app/finance/quotes', panel: 'quote' }}
        />
      )}
      {can(Permissions.invoiceRead) && (
        <ProjectList
          kind="invoices"
          title={t('finance.sections.invoices')}
          empty={t('finance.invoices.empty')}
          projectId={projectId}
          columns={invoiceColumns(t, lang)}
          fetch={(p, s) => listInvoices({ project: projectId, ...p }, s)}
          to={{ to: '/app/finance/invoices', panel: 'invoice' }}
        />
      )}
      {(can(Permissions.purchaseRead) || can(Permissions.purchaseRequest)) && (
        <ProjectList
          kind="purchases"
          title={t('finance.sections.purchases')}
          empty={t('finance.purchases.empty')}
          projectId={projectId}
          columns={purchaseColumns(t, lang)}
          fetch={(p, s) => listPurchases({ project: projectId, ...p }, s)}
          to={{ to: '/app/finance/purchases', panel: 'purchase' }}
        />
      )}
    </div>
  );
}

interface ProjectListProps<T> {
  kind: string;
  title: string;
  empty: string;
  projectId: string;
  columns: Column<T>[];
  fetch: (page: PageParams, signal: AbortSignal) => Promise<Page<T>>;
  /** Finance page opening the document slide-out. */
  to: {
    to: '/app/finance/quotes' | '/app/finance/invoices' | '/app/finance/purchases';
    panel: string;
  };
}

function ProjectList<T extends { id: string }>(props: ProjectListProps<T>) {
  const navigate = useNavigate();
  const { query, pagination } = usePagedList(
    [...financeKeys.list(props.kind), 'project'],
    { project: props.projectId },
    (f, signal) => props.fetch({ cursor: f.cursor, limit: f.limit }, signal),
    { limit: LIMIT },
  );
  return (
    <PanelSection title={props.title}>
      <DataTable
        label={props.title}
        columns={props.columns}
        rows={query.data?.items}
        getRowId={(row) => row.id}
        isLoading={query.isPending}
        error={query.error}
        onRetry={() => query.refetch()}
        empty={<EmptyState compact title={props.empty} />}
        onRowAction={(row) =>
          navigate({ to: props.to.to, search: { panel: props.to.panel, id: row.id } })
        }
        pagination={pagination}
      />
    </PanelSection>
  );
}
