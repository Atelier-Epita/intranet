import { useMutation } from '@tanstack/react-query';
import { useNavigate } from '@tanstack/react-router';
import { Button } from '@ui/base/buttons/button';
import { Edit01, Trash01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import {
  changeQuoteStatus,
  convertQuote,
  deleteQuote,
  getQuote,
  quotePdf,
} from '../../api/finance';
import type { Quote, QuoteStatus } from '../../api/financeTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { ActionBar, KeepOpen } from '../../components/ActionBar';
import { DocModal } from '../../components/overlay/DocModal';
import { useActionDialog } from '../../components/overlay/useActionDialog';
import { toast } from '../../components/toast';
import { formatDate } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { capable } from './access';
import { DocHeader } from './DocHeader';
import { LinesTable } from './LinesTable';
import { useDocModal, useFinancePanel } from './overlays';
import { DraftPdfButton, useFrozenPrint } from './PrintFields';
import { financeKeys, QUOTE_TRANSITIONS } from './queries';
import { SignatureSection } from './SignatureSection';
import { TotalsView } from './TotalsView';
import { DownloadButton, FinanceStatus } from './ui';
import { useStoreDoc } from './useStoreDoc';

/** Quote details (`?panel=quote&id=…`): details, status transitions, PDF, conversion. */
export function QuotePanel() {
  const { t } = useTranslation();
  const panel = useFinancePanel('quote');
  return (
    <DocModal
      panel={panel}
      queryKey={(id) => financeKeys.detail('quotes', id)}
      load={getQuote}
      title={(q) =>
        q
          ? t('finance.quotes.title', { number: q.number || t('finance.quotes.draftNumber') })
          : t('finance.sections.quotes')
      }
      status={(q) => <FinanceStatus kind="quote" status={q.status} />}
    >
      {(quote) => <QuoteDetails quote={quote} onDeleted={panel.close} />}
    </DocModal>
  );
}

function QuoteDetails({ quote, onDeleted }: { quote: Quote; onDeleted: () => void }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const navigate = useNavigate();
  const editor = useDocModal('quote-edit');
  const dialog = useActionDialog();
  const store = useStoreDoc('quotes');
  const move = useMutation({
    mutationFn: (status: QuoteStatus) => changeQuoteStatus(quote.id, status),
    onSuccess: (q) => {
      void store(q);
      toast.success(t('finance.quotes.statusChanged'));
    },
  });
  const convert = useMutation({
    mutationFn: () => convertQuote(quote.id),
    onSuccess: async (res) => {
      void store(res.quote);
      toast.success(t('finance.quotes.converted'));
      await navigate({
        to: '/app/finance/invoices',
        search: { panel: 'invoice', id: res.invoice.id },
      });
    },
  });
  const frozenPrint = useFrozenPrint(quote);
  const editable = capable(quote, 'edit', quote.status === 'draft' && can(Permissions.quoteUpdate));
  const canConvert = capable(
    quote,
    'convert',
    quote.status === 'signed' &&
      !quote.invoice_id &&
      can(Permissions.quoteUpdate) &&
      can(Permissions.invoiceCreate),
  );
  const canMove = capable(quote, 'change_status', can(Permissions.quoteUpdate));
  const canDelete = capable(
    quote,
    'delete',
    quote.status === 'draft' && can(Permissions.quoteDelete),
  );

  return (
    <div className="flex flex-col gap-6">
      <ActionBar>
        {editable && (
          <Button
            color="secondary"
            size="sm"
            iconLeading={Edit01}
            onPress={() => editor.open({ doc: quote.id })}
          >
            {t('common.edit')}
          </Button>
        )}
        <KeepOpen>
          {quote.status === 'draft' ? (
            <DraftPdfButton
              doc={quote}
              label={t('finance.quotes.pdf')}
              fetch={(print) => quotePdf(quote.id, print)}
            />
          ) : (
            <DownloadButton label={t('finance.quotes.pdf')} fetch={() => quotePdf(quote.id)} />
          )}
        </KeepOpen>
        {canMove &&
          QUOTE_TRANSITIONS[quote.status].map((s) => (
            <Button
              key={s}
              color="secondary"
              size="sm"
              isDisabled={move.isPending}
              onPress={() => move.mutate(s)}
            >
              {t(`finance.quotes.moveTo.${s}`)}
            </Button>
          ))}
        {canConvert && (
          <Button
            size="sm"
            isLoading={convert.isPending}
            showTextWhileLoading
            onPress={() => convert.mutate()}
          >
            {t('finance.quotes.convert')}
          </Button>
        )}
        {quote.invoice_id && (
          <Button
            color="link-color"
            size="sm"
            onPress={() =>
              navigate({
                to: '/app/finance/invoices',
                search: { panel: 'invoice', id: quote.invoice_id },
              })
            }
          >
            {t('finance.quotes.seeInvoice')}
          </Button>
        )}
        {canDelete && (
          <Button
            color="secondary-destructive"
            size="sm"
            iconLeading={Trash01}
            onPress={() =>
              dialog.askDelete({
                title: t('finance.quotes.deleteConfirm'),
                run: () => deleteQuote(quote.id),
                invalidate: financeKeys.list('quotes'),
                onDone: onDeleted,
              })
            }
          >
            {t('common.delete')}
          </Button>
        )}
      </ActionBar>
      {move.isError && <ProblemAlert error={move.error} />}
      {convert.isError && <ProblemAlert error={convert.error} />}
      <SignatureSection kind="quotes" doc={quote} />
      <DocHeader
        doc={quote}
        extra={[
          {
            label: t('finance.quotes.validUntil'),
            value: formatDate(quote.valid_until, i18n.language),
          },
          quote.status !== 'draft' && frozenPrint,
        ]}
      />
      <LinesTable lines={quote.lines} />
      <TotalsView totals={quote.totals} title={t('finance.totals.saved')} />
      {quote.notes && <p className="whitespace-pre-line text-sm text-tertiary">{quote.notes}</p>}
      {dialog.element}
    </div>
  );
}
