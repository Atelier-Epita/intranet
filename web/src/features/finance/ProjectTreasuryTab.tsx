import { keepPreviousData, useQuery } from '@tanstack/react-query';
import type { ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import { listInvoices, listQuotes } from '../../api/finance';
import { listPurchases } from '../../api/financeOps';
import type { Page, PageParams } from '../../api/types';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { Pagination } from '../../components/Pagination';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { InvoiceTable } from './InvoicesPage';
import { PurchaseTable } from './PurchasesPage';
import { QuoteTable } from './QuotesPage';
import { financeKeys } from './queries';

const LIMIT = 10;

/** Quotes, invoices and purchase requests of a project (project-scoped permissions). */
export function ProjectTreasuryTab({ projectId }: { projectId: string }) {
  const { t } = useTranslation();
  const { can } = useSession();
  return (
    <section aria-labelledby="treasury-title">
      <h2 id="treasury-title">{t('projects.tabs.treasury')}</h2>
      {can(Permissions.quoteRead) && (
        <ProjectList
          kind="quotes"
          title={t('finance.sections.quotes')}
          projectId={projectId}
          fetch={(p, s) => listQuotes({ project: projectId, ...p }, s)}
          render={(items) => <QuoteTable quotes={items} />}
        />
      )}
      {can(Permissions.invoiceRead) && (
        <ProjectList
          kind="invoices"
          title={t('finance.sections.invoices')}
          projectId={projectId}
          fetch={(p, s) => listInvoices({ project: projectId, ...p }, s)}
          render={(items) => <InvoiceTable invoices={items} />}
        />
      )}
      {(can(Permissions.purchaseRead) || can(Permissions.purchaseRequest)) && (
        <ProjectList
          kind="purchases"
          title={t('finance.sections.purchases')}
          projectId={projectId}
          fetch={(p, s) => listPurchases({ project: projectId, ...p }, s)}
          render={(items) => <PurchaseTable purchases={items} />}
        />
      )}
    </section>
  );
}

interface ProjectListProps<T> {
  kind: string;
  title: string;
  projectId: string;
  fetch: (page: PageParams, signal: AbortSignal) => Promise<Page<T>>;
  render: (items: T[]) => ReactNode;
}

function ProjectList<T>({ kind, title, projectId, fetch, render }: ProjectListProps<T>) {
  const pager = useCursorPagination(projectId);
  const query = useQuery({
    queryKey: [...financeKeys.list(kind), 'project', projectId, pager.cursor],
    queryFn: ({ signal }) => fetch({ cursor: pager.cursor, limit: LIMIT }, signal),
    placeholderData: keepPreviousData,
  });
  return (
    <section className="section" aria-label={title}>
      <h3>{title}</h3>
      <QueryState query={query}>
        {(page) => (
          <>
            {render(page.items)}
            <Pagination {...pager.props(page.next_cursor)} />
          </>
        )}
      </QueryState>
    </section>
  );
}
