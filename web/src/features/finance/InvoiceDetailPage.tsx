import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Link, useNavigate } from '@tanstack/react-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import {
  deleteInvoice,
  getInvoice,
  invoicePdf,
  issueInvoice,
  updateInvoice,
} from '../../api/finance';
import type { Invoice, InvoiceInput } from '../../api/financeTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { ConfirmAction } from '../../components/ConfirmAction';
import { serverFieldErrors } from '../../lib/forms';
import { Permissions } from '../../lib/permissions';
import { capable } from './access';
import { DownloadButton, SensitiveHint, StatusBadge } from './common';
import { DocHeader } from './DocHeader';
import { DocumentForm } from './DocumentForm';
import { docValues } from './docForm';
import { IssuedInvoice } from './IssuedInvoice';
import { financeKeys } from './queries';
import { TotalsView } from './TotalsView';

/** Invoice or credit note: draft editor and issuance, or the read-only issued document. */
export function InvoiceDetailPage({ id }: { id: string }) {
  const { t } = useTranslation();
  const query = useQuery({
    queryKey: financeKeys.detail('invoices', id),
    queryFn: ({ signal }) => getInvoice(id, signal),
  });
  return (
    <section aria-labelledby="invoice-title">
      <p>
        <Link to="/app/finance/invoices">{t('finance.backToList')}</Link>
      </p>
      <QueryState query={query} lines={8}>
        {(inv) => <InvoiceView key={inv.version} invoice={inv} />}
      </QueryState>
    </section>
  );
}

function InvoiceView({ invoice }: { invoice: Invoice }) {
  const { t } = useTranslation();
  const credit = invoice.kind === 'credit_note';
  const number = invoice.number || t('finance.invoices.draftNumber');
  return (
    <>
      <div className="page-header">
        <h2 id="invoice-title">
          {t(credit ? 'finance.invoices.creditTitle' : 'finance.invoices.title', { number })}
        </h2>
        <StatusBadge kind="invoice" status={invoice.status} />
      </div>
      {credit && invoice.credited_invoice_id && (
        <p>
          <Link
            to="/app/finance/invoices/$invoiceId"
            params={{ invoiceId: invoice.credited_invoice_id }}
          >
            {t('finance.invoices.creditOf', {
              number: invoice.credited_number ?? invoice.credited_invoice_id,
            })}
          </Link>
        </p>
      )}
      {invoice.quote_id && (
        <p>
          <Link to="/app/finance/quotes/$quoteId" params={{ quoteId: invoice.quote_id }}>
            {t('finance.invoices.fromQuote')}
          </Link>
        </p>
      )}
      <DocHeader doc={invoice} />
      {invoice.status === 'draft' ? (
        <DraftInvoice invoice={invoice} />
      ) : (
        <IssuedInvoice invoice={invoice} />
      )}
    </>
  );
}

function DraftInvoice({ invoice }: { invoice: Invoice }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const navigate = useNavigate();
  const [initial] = useState(() => docValues(invoice, i18n.language));
  const refresh = (inv: Invoice) => {
    client.setQueryData(financeKeys.detail('invoices', inv.id), inv);
    void client.invalidateQueries({ queryKey: financeKeys.list('invoices') });
  };
  const save = useMutation({
    mutationFn: (input: InvoiceInput) => updateInvoice(invoice.id, input),
    onSuccess: refresh,
  });
  const issue = useMutation({ mutationFn: () => issueInvoice(invoice.id), onSuccess: refresh });
  const remove = useMutation({
    mutationFn: () => deleteInvoice(invoice.id),
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: financeKeys.list('invoices') });
      await navigate({ to: '/app/finance/invoices' });
    },
  });
  const credit = invoice.kind === 'credit_note';
  return (
    <>
      <div className="actions">
        <DownloadButton label={t('finance.invoices.pdf')} fetch={() => invoicePdf(invoice.id)} />
        {capable(invoice, 'delete', can(Permissions.invoiceDelete)) && (
          <ConfirmAction
            danger
            label={t('common.delete')}
            message={t('finance.invoices.deleteConfirm')}
            onConfirm={() => remove.mutateAsync()}
          />
        )}
      </div>
      {remove.isError && <ProblemAlert error={remove.error} />}
      {capable(invoice, 'edit', can(Permissions.invoiceUpdate)) ? (
        <DocumentForm
          kind="invoice"
          initial={initial}
          siteLocked
          serverErrors={serverFieldErrors(save.error)}
          pending={save.isPending}
          error={save.error}
          onSubmit={(input) =>
            save.mutate({ ...(input as InvoiceInput), site_id: invoice.site_id })
          }
        />
      ) : null}
      <TotalsView totals={invoice.totals} title={t('finance.totals.saved')} />
      {capable(invoice, 'issue', can(Permissions.invoiceIssue)) && (
        <section className="section" aria-labelledby="issue-title">
          <h3 id="issue-title">
            {t(credit ? 'finance.invoices.issueCredit' : 'finance.invoices.issue')}
          </h3>
          <SensitiveHint />
          <ConfirmAction
            label={t(credit ? 'finance.invoices.issueCredit' : 'finance.invoices.issue')}
            message={<p className="warning">{t('finance.invoices.issueWarning')}</p>}
            onConfirm={() => issue.mutateAsync()}
          />
          {issue.isError && <ProblemAlert error={issue.error} />}
        </section>
      )}
    </>
  );
}
