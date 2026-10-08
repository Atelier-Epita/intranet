import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { archiveInvoice, invoiceFacturX, invoicePdf } from '../../api/finance';
import { listPayments } from '../../api/financeOps';
import type { Invoice } from '../../api/financeTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { formatDate } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { capable, paymentAccess } from './access';
import { CreditNoteForm } from './CreditNoteForm';
import { DownloadButton, Money, SensitiveHint } from './common';
import { LinesTable } from './LinesTable';
import { PaymentForm } from './PaymentForm';
import { PaymentTable } from './PaymentTable';
import { amountDue, financeKeys } from './queries';
import { TotalsView } from './TotalsView';

/** Issued invoice or credit note: read-only document, files, credit notes and payments. */
export function IssuedInvoice({ invoice }: { invoice: Invoice }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const payments = paymentAccess(can);
  const [paying, setPaying] = useState(false);
  const archive = useMutation({
    mutationFn: () => archiveInvoice(invoice.id),
    onSuccess: (inv) => client.setQueryData(financeKeys.detail('invoices', inv.id), inv),
  });
  const lang = i18n.language;
  const due = amountDue(invoice);
  const credit = invoice.kind === 'credit_note';
  return (
    <>
      <p className="warning">{t('finance.invoices.immutable')}</p>
      <dl className="dl">
        <div className="dl-row">
          <dt>{t('finance.invoices.issueDate')}</dt>
          <dd>{formatDate(invoice.issue_date, lang)}</dd>
        </div>
        {!credit && (
          <>
            <div className="dl-row">
              <dt>{t('finance.invoices.dueDate')}</dt>
              <dd>{formatDate(invoice.due_date, lang)}</dd>
            </div>
            <div className="dl-row">
              <dt>{t('finance.invoices.paid')}</dt>
              <dd>
                <Money cents={invoice.paid_cents} />
              </dd>
            </div>
            <div className="dl-row">
              <dt>{t('finance.invoices.credited')}</dt>
              <dd>
                <Money cents={invoice.credited_cents} />
              </dd>
            </div>
            <div className="dl-row">
              <dt>{t('finance.invoices.due')}</dt>
              <dd>
                <strong>
                  <Money cents={due} />
                </strong>
              </dd>
            </div>
          </>
        )}
      </dl>
      <div className="actions">
        <DownloadButton label={t('finance.invoices.pdf')} fetch={() => invoicePdf(invoice.id)} />
        <DownloadButton
          label={t('finance.invoices.facturx')}
          fetch={() => invoiceFacturX(invoice.id)}
        />
      </div>
      {invoice.pdf?.state === 'pending' && (
        <div className="warning">
          <p>{t('finance.invoices.pdfPending', { attempts: invoice.pdf.attempts ?? 0 })}</p>
          {capable(invoice, 'archive', can(Permissions.invoiceIssue)) && (
            <button
              type="button"
              className="button"
              disabled={archive.isPending}
              onClick={() => archive.mutate()}
            >
              {t('finance.invoices.archive')}
            </button>
          )}
          {archive.isError && <ProblemAlert error={archive.error} />}
        </div>
      )}
      <LinesTable lines={invoice.lines} />
      <TotalsView totals={invoice.totals} title={t('finance.totals.saved')} />
      {invoice.mentions && invoice.mentions.length > 0 && (
        <details>
          <summary>{t('finance.invoices.mentions')}</summary>
          <ul>
            {invoice.mentions.map((m) => (
              <li key={m.code}>{m.text}</li>
            ))}
          </ul>
        </details>
      )}
      {!credit && capable(invoice, 'credit', can(Permissions.invoiceCreate)) && (
        <CreditNoteForm invoice={invoice} />
      )}
      {payments.read && (
        <section className="section" aria-labelledby="inv-payments">
          <div className="page-header">
            <h3 id="inv-payments">{t('finance.invoices.payments')}</h3>
            {capable(invoice, 'record_payment', payments.record && due > 0) &&
              !credit &&
              !paying && (
                <button type="button" className="button" onClick={() => setPaying(true)}>
                  {t('finance.payments.record')}
                </button>
              )}
          </div>
          {paying && (
            <>
              <SensitiveHint />
              <PaymentForm
                site={invoice.site_id}
                allocation={{ kind: 'invoice', id: invoice.id, amount_cents: due }}
                incoming
                onDone={() => setPaying(false)}
              />
            </>
          )}
          <InvoicePayments invoice={invoice} />
        </section>
      )}
    </>
  );
}

function InvoicePayments({ invoice }: { invoice: Invoice }) {
  const { t } = useTranslation();
  const query = useQuery({
    queryKey: [...financeKeys.list('payments'), invoice.site_id, invoice.id],
    queryFn: ({ signal }) =>
      listPayments({ site: invoice.site_id, document: invoice.id, limit: 50 }, signal),
  });
  return (
    <QueryState query={query}>
      {(page) =>
        page.items.length === 0 ? (
          <p className="muted">{t('finance.invoices.noPayments')}</p>
        ) : (
          <PaymentTable payments={page.items} />
        )
      }
    </QueryState>
  );
}
