import { Button } from '@ui/base/buttons/button';
import { Check, Link01, MessageAlertCircle, XClose } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import {
  answerReceivedInvoice,
  getReceivedInvoice,
  type ReceivedInvoice,
} from '../../api/eInvoicing';
import { ActionBar, KeepOpen } from '../../components/ActionBar';
import { DataTable } from '../../components/data-table/DataTable';
import { DocModal } from '../../components/overlay/DocModal';
import { useActionDialog } from '../../components/overlay/useActionDialog';
import { formatDate } from '../../lib/dates';
import { formatMoney } from '../../lib/money';
import { ResourceLink } from '../hovercard/HoverCard';
import { capable } from './access';
import { Lifecycle, PlatformReasons } from './Lifecycle';
import { useFinancePanel } from './overlays';
import { financeKeys } from './queries';
import { AnswerModal, AttachPurchaseModal } from './ReceivedInvoiceModals';
import { Callout, DetailList, FileButton, FinanceStatus, PanelSection } from './ui';
import { useStoreDoc } from './useStoreDoc';

/** Details of a received invoice (`?panel=received&id=…`). */
export function ReceivedInvoicePanel() {
  const { t } = useTranslation();
  const panel = useFinancePanel('received');
  return (
    <DocModal
      panel={panel}
      queryKey={(id) => financeKeys.detail('received-invoices', id)}
      load={getReceivedInvoice}
      title={(r) =>
        r
          ? t(`finance.received.${r.credit_note ? 'creditTitle' : 'title'}`, {
              number: r.invoice.number,
            })
          : t('finance.sections.received')
      }
      status={(r) => <FinanceStatus kind="received" status={r.status} />}
    >
      {(received) => <Details received={received} />}
    </DocModal>
  );
}

function Details({ received: r }: { received: ReceivedInvoice }) {
  const { t, i18n } = useTranslation();
  const { invoice, problems = [] } = r;
  const money = (cents: number) => formatMoney(cents, i18n.language, invoice.currency);
  return (
    <div className="flex flex-col gap-6">
      <Actions received={r} />
      {r.unreadable && <Callout>{t('finance.received.unreadable')}</Callout>}
      {problems.length > 0 && (
        <PlatformReasons title={t('finance.received.answerRejected')} reasons={problems} />
      )}
      {!r.unreadable && (
        <>
          <DetailList
            items={[
              { label: t('finance.fields.supplier'), value: invoice.seller.name },
              invoice.seller.siren && {
                label: t('finance.parties.fields.siren'),
                value: invoice.seller.siren,
              },
              invoice.seller.vat_number && {
                label: t('finance.parties.fields.vat_number'),
                value: invoice.seller.vat_number,
              },
              {
                label: t('finance.invoices.issueDate'),
                value: formatDate(invoice.issue_date, i18n.language),
              },
              invoice.due_date && {
                label: t('finance.invoices.dueDate'),
                value: formatDate(invoice.due_date, i18n.language),
              },
              invoice.order_reference && {
                label: t('finance.received.order'),
                value: invoice.order_reference,
              },
              invoice.preceding_number && {
                label: t('finance.received.preceding'),
                value: invoice.preceding_number,
              },
              invoice.iban && { label: t('finance.settings.iban'), value: invoice.iban },
              r.purchase_id && {
                label: t('finance.received.purchase'),
                value: (
                  <ResourceLink kind="purchase" id={r.purchase_id}>
                    {t('finance.received.openPurchase')}
                  </ResourceLink>
                ),
              },
            ]}
          />
          <DataTable
            label={t('finance.received.lines')}
            columns={[
              {
                id: 'description',
                header: t('finance.received.description'),
                isRowHeader: true,
                cell: (l) => l.description || '—',
              },
              {
                id: 'quantity',
                header: t('finance.received.quantity'),
                hideBelow: 'sm',
                cell: (l) => decimal(l.quantity, i18n.language),
              },
              {
                id: 'rate',
                header: t('finance.received.vatRate'),
                hideBelow: 'sm',
                cell: (l) => `${decimal(l.vat_rate, i18n.language)} %`,
              },
              {
                id: 'net',
                header: t('finance.received.net'),
                className: 'text-right',
                cell: (l) => money(l.net_cents),
              },
            ]}
            rows={invoice.lines.map((l, i) => ({ ...l, id: String(i) }))}
            getRowId={(l) => l.id}
          />
          <DetailList
            items={[
              { label: t('finance.received.net'), value: money(invoice.net_cents) },
              { label: t('finance.received.vat'), value: money(invoice.vat_cents) },
              {
                label: t('finance.received.gross'),
                value: <strong>{money(invoice.gross_cents)}</strong>,
              },
              { label: t('finance.received.due'), value: money(invoice.due_cents) },
            ]}
          />
        </>
      )}
      {r.events.length > 0 && (
        <PanelSection title={t('finance.received.history')}>
          <Lifecycle events={r.events} />
        </PanelSection>
      )}
    </div>
  );
}

/** Decimal of an invoice in the current language, as is when it is not a number. */
function decimal(value: string | undefined, lang: string): string {
  if (!value) return '—';
  const n = Number(value);
  return Number.isFinite(n) ? n.toLocaleString(lang, { maximumFractionDigits: 4 }) : value;
}

function Actions({ received: r }: { received: ReceivedInvoice }) {
  const { t } = useTranslation();
  const store = useStoreDoc('received-invoices');
  const dialog = useActionDialog();
  const [modal, setModal] = useState<'disputed' | 'refused' | 'attach' | null>(null);
  const close = () => setModal(null);
  const answer = capable(r, 'answer', false);
  return (
    <>
      <ActionBar>
        {answer && (
          <Button
            size="sm"
            iconLeading={Check}
            onPress={() =>
              dialog.ask({
                title: t('finance.received.approve'),
                description: t('finance.received.approveConfirm'),
                confirmLabel: t('finance.received.approve'),
                success: t('finance.received.answered'),
                run: async () => store(await answerReceivedInvoice(r.id, { status: 'approved' })),
              })
            }
          >
            {t('finance.received.approve')}
          </Button>
        )}
        {capable(r, 'attach', false) && (
          <Button
            size="sm"
            color="secondary"
            iconLeading={Link01}
            onPress={() => setModal('attach')}
          >
            {t('finance.received.attach')}
          </Button>
        )}
        {answer && r.status !== 'disputed' && (
          <Button
            size="sm"
            color="secondary"
            iconLeading={MessageAlertCircle}
            onPress={() => setModal('disputed')}
          >
            {t('finance.received.dispute')}
          </Button>
        )}
        {answer && !r.purchase_id && (
          <Button
            size="sm"
            color="secondary-destructive"
            iconLeading={XClose}
            onPress={() => setModal('refused')}
          >
            {t('finance.received.refuse')}
          </Button>
        )}
        {(r.readable_file_id || r.file_id) && (
          <KeepOpen>
            <FileButton
              id={(r.readable_file_id || r.file_id) as string}
              label={t('finance.received.file')}
            />
          </KeepOpen>
        )}
        {r.readable_file_id && r.file_id && (
          <KeepOpen>
            <FileButton id={r.file_id} label={t('finance.received.original')} />
          </KeepOpen>
        )}
      </ActionBar>
      {(modal === 'disputed' || modal === 'refused') && (
        <AnswerModal received={r} status={modal} onClose={close} />
      )}
      {modal === 'attach' && <AttachPurchaseModal received={r} onClose={close} />}
      {dialog.element}
    </>
  );
}
