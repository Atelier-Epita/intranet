import { Button } from '@ui/base/buttons/button';
import { Edit01, Send01, Trash01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { deleteInvoice, getInvoice, invoicePdf, issueInvoice } from '../../api/finance';
import type { Invoice } from '../../api/financeTypes';
import { useSession } from '../../app/SessionContext';
import { DocSlideout } from '../../components/overlay/DocSlideout';
import { useActionDialog } from '../../components/overlay/useActionDialog';
import { Permissions } from '../../lib/permissions';
import { ResourceLink } from '../hovercard/HoverCard';
import { capable } from './access';
import { DocHeader } from './DocHeader';
import { IssuedInvoice } from './IssuedInvoice';
import { LinesTable } from './LinesTable';
import { useDocModal, useFinancePanel } from './overlays';
import { financeKeys } from './queries';
import { TotalsView } from './TotalsView';
import { ActionRow, Callout, DownloadButton, InvoiceStatus } from './ui';
import { useStoreDoc } from './useStoreDoc';

const LINK = 'font-medium text-brand-secondary text-sm hover:underline';

/** Invoice / credit note slide-out (`?panel=invoice&id=…`). */
export function InvoicePanel() {
  const { t } = useTranslation();
  const panel = useFinancePanel('invoice');
  return (
    <DocSlideout
      panel={panel}
      queryKey={(id) => financeKeys.detail('invoices', id)}
      load={getInvoice}
      title={(inv) =>
        inv
          ? t(`finance.invoices.${inv.kind === 'credit_note' ? 'creditTitle' : 'title'}`, {
              number: inv.number || t('finance.invoices.draftNumber'),
            })
          : t('finance.sections.invoices')
      }
      status={(inv) => <InvoiceStatus invoice={inv} />}
    >
      {(invoice) => <InvoiceDetails invoice={invoice} onDeleted={panel.close} />}
    </DocSlideout>
  );
}

function InvoiceDetails({ invoice, onDeleted }: { invoice: Invoice; onDeleted: () => void }) {
  const { t } = useTranslation();
  return (
    <div className="flex flex-col gap-6">
      {(invoice.credited_invoice_id || invoice.quote_id) && (
        <div className="flex flex-wrap gap-4">
          {invoice.kind === 'credit_note' && invoice.credited_invoice_id && (
            <ResourceLink kind="invoice" id={invoice.credited_invoice_id} className={LINK}>
              {t('finance.invoices.creditOf', {
                number: invoice.credited_number ?? invoice.credited_invoice_id,
              })}
            </ResourceLink>
          )}
          {invoice.quote_id && (
            <ResourceLink kind="quote" id={invoice.quote_id} className={LINK}>
              {t('finance.invoices.fromQuote')}
            </ResourceLink>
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
  const store = useStoreDoc('invoices');
  const editor = useDocModal('invoice-edit');
  const dialog = useActionDialog();
  const credit = invoice.kind === 'credit_note';
  const issueLabel = t(credit ? 'finance.invoices.issueCredit' : 'finance.invoices.issue');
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
                success: t('finance.invoices.issued'),
                run: async () => store(await issueInvoice(invoice.id)),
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
              dialog.askDelete({
                title: t('finance.invoices.deleteConfirm'),
                run: () => deleteInvoice(invoice.id),
                invalidate: financeKeys.list('invoices'),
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
