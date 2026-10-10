import { useQuery, useQueryClient } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { Button } from '@ui/base/buttons/button';
import { Edit01, Send01, Trash01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { deleteInvoice, getInvoice, invoicePdf, issueInvoice } from '../../api/finance';
import type { Invoice } from '../../api/financeTypes';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { AppSlideout } from '../../components/overlay/AppSlideout';
import { Permissions } from '../../lib/permissions';
import { capable } from './access';
import { DocHeader } from './DocHeader';
import { IssuedInvoice } from './IssuedInvoice';
import { LinesTable } from './LinesTable';
import { useEditorModal, useFinancePanel } from './overlays';
import { financeKeys } from './queries';
import { TotalsView } from './TotalsView';
import { ActionRow, Callout, DownloadButton, FinanceStatus } from './ui';
import { useActionDialog } from './useActionDialog';

const LINK = 'font-medium text-brand-secondary text-sm hover:underline';

/** Invoice / credit note slide-out (`?panel=invoice&id=…`). */
export function InvoicePanel() {
  const { t } = useTranslation();
  const panel = useFinancePanel('invoice');
  const id = panel.id ?? '';
  const query = useQuery({
    queryKey: financeKeys.detail('invoices', id),
    queryFn: ({ signal }) => getInvoice(id, signal),
    enabled: panel.isOpen && id !== '',
  });
  const inv = query.data;
  const number = inv?.number || t('finance.invoices.draftNumber');
  return (
    <AppSlideout
      isOpen={panel.isOpen && id !== ''}
      onOpenChange={panel.onOpenChange}
      size="lg"
      title={
        inv
          ? t(
              inv.kind === 'credit_note'
                ? 'finance.invoices.creditTitle'
                : 'finance.invoices.title',
              {
                number,
              },
            )
          : t('finance.sections.invoices')
      }
      description={inv && <FinanceStatus kind="invoice" status={inv.status} />}
    >
      <QueryState query={query} lines={8}>
        {(invoice) => <InvoiceDetails invoice={invoice} onDeleted={panel.close} />}
      </QueryState>
    </AppSlideout>
  );
}

function InvoiceDetails({ invoice, onDeleted }: { invoice: Invoice; onDeleted: () => void }) {
  const { t } = useTranslation();
  return (
    <div className="flex flex-col gap-6">
      {(invoice.credited_invoice_id || invoice.quote_id) && (
        <div className="flex flex-wrap gap-4">
          {invoice.kind === 'credit_note' && invoice.credited_invoice_id && (
            <Link
              to="/app/finance/invoices"
              search={{ panel: 'invoice', id: invoice.credited_invoice_id }}
              className={LINK}
            >
              {t('finance.invoices.creditOf', {
                number: invoice.credited_number ?? invoice.credited_invoice_id,
              })}
            </Link>
          )}
          {invoice.quote_id && (
            <Link
              to="/app/finance/quotes"
              search={{ panel: 'quote', id: invoice.quote_id }}
              className={LINK}
            >
              {t('finance.invoices.fromQuote')}
            </Link>
          )}
        </div>
      )}
      {invoice.status === 'draft' ? (
        <DraftInvoice invoice={invoice} onDeleted={onDeleted} />
      ) : (
        <IssuedInvoice invoice={invoice} />
      )}
    </div>
  );
}

function DraftInvoice({ invoice, onDeleted }: { invoice: Invoice; onDeleted: () => void }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const editor = useEditorModal('invoice-edit');
  const dialog = useActionDialog();
  const credit = invoice.kind === 'credit_note';
  const issueLabel = t(credit ? 'finance.invoices.issueCredit' : 'finance.invoices.issue');
  const refreshList = () => client.invalidateQueries({ queryKey: financeKeys.list('invoices') });
  return (
    <>
      <ActionRow>
        {capable(invoice, 'issue', can(Permissions.invoiceIssue)) && (
          <Button
            size="sm"
            iconLeading={Send01}
            onPress={() =>
              dialog.ask({
                title: issueLabel,
                description: <Callout>{t('finance.invoices.issueWarning')}</Callout>,
                confirmLabel: issueLabel,
                sensitive: true,
                success: t('finance.invoices.issued'),
                run: async () => {
                  const issued = await issueInvoice(invoice.id);
                  client.setQueryData(financeKeys.detail('invoices', issued.id), issued);
                  await refreshList();
                },
              })
            }
          >
            {issueLabel}
          </Button>
        )}
        {capable(invoice, 'edit', can(Permissions.invoiceUpdate)) && (
          <Button
            color="secondary"
            size="sm"
            iconLeading={Edit01}
            onPress={() => editor.open({ doc: invoice.id })}
          >
            {t('common.edit')}
          </Button>
        )}
        <DownloadButton label={t('finance.invoices.pdf')} fetch={() => invoicePdf(invoice.id)} />
        {capable(invoice, 'delete', can(Permissions.invoiceDelete)) && (
          <Button
            color="secondary-destructive"
            size="sm"
            iconLeading={Trash01}
            onPress={() =>
              dialog.ask({
                title: t('finance.invoices.deleteConfirm'),
                confirmLabel: t('common.delete'),
                destructive: true,
                success: t('finance.deleted'),
                run: async () => {
                  await deleteInvoice(invoice.id);
                  await refreshList();
                },
                onDone: onDeleted,
              })
            }
          >
            {t('common.delete')}
          </Button>
        )}
      </ActionRow>
      <DocHeader doc={invoice} />
      <LinesTable lines={invoice.lines} />
      <TotalsView totals={invoice.totals} title={t('finance.totals.saved')} />
      {dialog.element}
    </>
  );
}
