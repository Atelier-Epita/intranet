import { useNavigate } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import { listInvoices, listQuotes } from '../../api/finance';
import { listPurchases } from '../../api/financeOps';
import type { Page, PageParams } from '../../api/types';
import { useSession } from '../../app/SessionContext';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { Permissions } from '../../lib/permissions';
import { usePagedList } from '../../lib/usePagedList';
import { invoiceColumns, purchaseColumns, quoteColumns } from './columns';
import { financeKeys } from './queries';
import { PanelSection } from './ui';

/** Quotes, invoices and purchase requests of a project (project-scoped permissions). */
export function ProjectTreasuryTab({ projectId }: { projectId: string }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const lang = i18n.language;
  return (
    <div className="flex flex-col gap-6" data-ui>
      {can(Permissions.quoteRead) && (
        <ProjectList
          kind="quote"
          projectId={projectId}
          columns={quoteColumns(t, lang)}
          fetch={listQuotes}
        />
      )}
      {can(Permissions.invoiceRead) && (
        <ProjectList
          kind="invoice"
          projectId={projectId}
          columns={invoiceColumns(t, lang)}
          fetch={listInvoices}
        />
      )}
      {(can(Permissions.purchaseRead) || can(Permissions.purchaseRequest)) && (
        <ProjectList
          kind="purchase"
          projectId={projectId}
          columns={purchaseColumns(t, lang)}
          fetch={listPurchases}
        />
      )}
    </div>
  );
}

interface ProjectListProps<T> {
  kind: 'quote' | 'invoice' | 'purchase';
  projectId: string;
  columns: Column<T>[];
  fetch: (
    filters: { project: string; sort: string } & PageParams,
    signal: AbortSignal,
  ) => Promise<Page<T>>;
}

function ProjectList<T extends { id: string }>(props: ProjectListProps<T>) {
  const { kind, projectId, columns, fetch } = props;
  const { t } = useTranslation();
  const navigate = useNavigate();
  const list = usePagedList(
    [...financeKeys.list(`${kind}s`), 'project'],
    { project: projectId, sort: '-date' },
    fetch,
    { limit: 10 },
  );
  const title = t(`finance.sections.${kind}s`);
  return (
    <PanelSection title={title}>
      <DataTable
        {...list}
        label={title}
        columns={columns}
        getRowId={(row) => row.id}
        empty={<EmptyState compact title={t(`finance.${kind}s.empty`)} />}
        onRowAction={(row) =>
          navigate({ to: `/app/finance/${kind}s`, search: { panel: kind, id: row.id } })
        }
      />
    </PanelSection>
  );
}
