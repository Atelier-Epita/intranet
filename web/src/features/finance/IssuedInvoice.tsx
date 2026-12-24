import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Plus, ReverseLeft } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { archiveInvoice, invoiceFacturX, invoicePdf } from '../../api/finance';
import { listPayments } from '../../api/financeOps';
import type { Invoice } from '../../api/financeTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { ActionBar, KeepOpen } from '../../components/ActionBar';
import { formatDate } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { usePagedList } from '../../lib/usePagedList';
import { capable, paymentAccess } from './access';
import { CreditNoteModal } from './CreditNoteModal';
import { DocHeader } from './DocHeader';
import { LinesTable } from './LinesTable';
import { useDocModal } from './overlays';
import { PaymentFormModal } from './PaymentFormModal';
import { PaymentTable } from './PaymentTable';
import { useFrozenPrint } from './PrintFields';
import { amountDue, financeKeys } from './queries';
import { TotalsView } from './TotalsView';
import { TransmissionSection } from './TransmissionSection';
import { Callout, DownloadButton, FileButton, Money, PanelSection } from './ui';

/** Issued invoice or credit note: read-only document, files, credit notes and payments. */
export function IssuedInvoice({ invoice }: { invoice: Invoice }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const payments = paymentAccess(can);
  const creditModal = useDocModal('credit-note');
  const payModal = useDocModal('invoice-payment');
  const archive = useMutation({
    mutationFn: () => archiveInvoice(invoice.id),
    onSuccess: (inv) => client.setQueryData(financeKeys.detail('invoices', inv.id), inv),
  });
  const frozenPrint = useFrozenPrint(invoice);
  const lang = i18n.language;
  const due = amountDue(invoice);
  const credit = invoice.kind === 'credit_note';
  const canCredit = !credit && capable(invoice, 'credit', can(Permissions.invoiceCreate));
  const canPay = !credit && capable(invoice, 'record_payment', payments.record && due > 0);
  return (
    <>
      <Callout>{t('finance.invoices.immutable')}</Callout>
      {(invoice.provisional_paid_cents ?? 0) > 0 && (
        <Callout>
          {t('finance.invoices.provisionalNote')} <Money cents={invoice.provisional_paid_cents} />
        </Callout>
      )}
      <ActionBar>
        <KeepOpen>
          <DownloadButton label={t('finance.invoices.pdf')} fetch={() => invoicePdf(invoice.id)} />
        </KeepOpen>
        <KeepOpen>
          <DownloadButton
            label={t('finance.invoices.facturx')}
            fetch={() => invoiceFacturX(invoice.id)}
          />
        </KeepOpen>
        {invoice.signature && (
          <KeepOpen>
            <FileButton id={invoice.signature.file_id} label={t('finance.signature.signedPdf')} />
          </KeepOpen>
        )}
        {canCredit && (
          <Button
            color="secondary"
            size="sm"
            iconLeading={ReverseLeft}
            onPress={() => creditModal.open()}
          >
            {t('finance.invoices.credit')}
          </Button>
        )}
      </ActionBar>
      {invoice.pdf?.state === 'pending' && (
        <Callout>
          <div className="flex flex-wrap items-center justify-between gap-2">
            <span>{t('finance.invoices.pdfPending', { attempts: invoice.pdf.attempts ?? 0 })}</span>
            {capable(invoice, 'archive', can(Permissions.invoiceIssue)) && (
              <Button
                color="secondary"
                size="sm"
                isLoading={archive.isPending}
                onPress={() => archive.mutate()}
              >
                {t('finance.invoices.archive')}
              </Button>
            )}
          </div>
        </Callout>
      )}
      {archive.isError && <ProblemAlert error={archive.error} />}
      <TransmissionSection invoice={invoice} />
      <DocHeader
        doc={invoice}
        extra={[
          { label: t('finance.invoices.issueDate'), value: formatDate(invoice.issue_date, lang) },
          !credit && {
            label: t('finance.invoices.dueDate'),
            value: formatDate(invoice.due_date, lang),
          },
          !credit && {
            label: t('finance.invoices.paid'),
            value: <Money cents={invoice.paid_cents} />,
          },
          !credit && {
            label: t('finance.invoices.credited'),
            value: <Money cents={invoice.credited_cents} />,
          },
          !credit && {
            label: t('finance.invoices.due'),
            value: (
              <strong>
                <Money cents={due} />
              </strong>
            ),
          },
          frozenPrint,
        ]}
      />
      <LinesTable lines={invoice.lines} />
      <TotalsView totals={invoice.totals} title={t('finance.totals.saved')} />
      {invoice.mentions && invoice.mentions.length > 0 && (
        <details className="rounded-xl bg-secondary p-3 text-sm ring-1 ring-secondary">
          <summary className="cursor-pointer font-semibold text-primary">
            {t('finance.invoices.mentions')}
          </summary>
          <ul className="mt-2 list-disc pl-5 text-tertiary">
            {invoice.mentions.map((m) => (
              <li key={m.code}>{m.text}</li>
            ))}
          </ul>
        </details>
      )}
      {payments.read && (
        <PanelSection
          title={t('finance.invoices.payments')}
          actions={
            canPay && (
              <Button
                color="secondary"
                size="sm"
                iconLeading={Plus}
                onPress={() => payModal.open()}
              >
                {t('finance.payments.record')}
              </Button>
            )
          }
        >
          <InvoicePayments invoice={invoice} />
        </PanelSection>
      )}
      {canCredit && creditModal.isOpen && (
        <CreditNoteModal invoice={invoice} onClose={creditModal.close} />
      )}
      {canPay && payModal.isOpen && (
        <PaymentFormModal
          site={invoice.site_id}
          allocation={{ kind: 'invoice', id: invoice.id, amount_cents: due }}
          incoming
          onClose={payModal.close}
        />
      )}
    </>
  );
}

function InvoicePayments({ invoice }: { invoice: Invoice }) {
  const { t } = useTranslation();
  const list = usePagedList(
    [...financeKeys.list('payments'), 'document'],
    { site: invoice.site_id, document: invoice.id, sort: '-date' },
    listPayments,
  );
  return <PaymentTable {...list} empty={t('finance.invoices.noPayments')} />;
}
