import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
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
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { AppSlideout } from '../../components/overlay/AppSlideout';
import { toast } from '../../components/toast';
import { formatDate } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { capable } from './access';
import { DocHeader } from './DocHeader';
import { LinesTable } from './LinesTable';
import { useEditorModal, useFinancePanel } from './overlays';
import { financeKeys, QUOTE_TRANSITIONS } from './queries';
import { TotalsView } from './TotalsView';
import { ActionRow, DownloadButton, FinanceStatus } from './ui';
import { useActionDialog } from './useActionDialog';

/** Quote slide-out (`?panel=quote&id=…`): details, status transitions, PDF, conversion. */
export function QuotePanel() {
  const { t } = useTranslation();
  const panel = useFinancePanel('quote');
  const id = panel.id ?? '';
  const query = useQuery({
    queryKey: financeKeys.detail('quotes', id),
    queryFn: ({ signal }) => getQuote(id, signal),
    enabled: panel.isOpen && id !== '',
  });
  const q = query.data;
  return (
    <AppSlideout
      isOpen={panel.isOpen && id !== ''}
      onOpenChange={panel.onOpenChange}
      size="lg"
      title={
        q
          ? t('finance.quotes.title', { number: q.number || t('finance.quotes.draftNumber') })
          : t('finance.sections.quotes')
      }
      description={q && <FinanceStatus kind="quote" status={q.status} />}
    >
      <QueryState query={query} lines={8}>
        {(quote) => <QuoteDetails quote={quote} onDeleted={panel.close} />}
      </QueryState>
    </AppSlideout>
  );
}

function QuoteDetails({ quote, onDeleted }: { quote: Quote; onDeleted: () => void }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const navigate = useNavigate();
  const editor = useEditorModal('quote-edit');
  const dialog = useActionDialog();
  const refresh = (q: Quote) => {
    client.setQueryData(financeKeys.detail('quotes', q.id), q);
    void client.invalidateQueries({ queryKey: financeKeys.list('quotes') });
  };
  const move = useMutation({
    mutationFn: (status: QuoteStatus) => changeQuoteStatus(quote.id, status),
    onSuccess: (q) => {
      refresh(q);
      toast.success(t('finance.quotes.statusChanged'));
    },
  });
  const convert = useMutation({
    mutationFn: () => convertQuote(quote.id),
    onSuccess: async (res) => {
      refresh(res.quote);
      toast.success(t('finance.quotes.converted'));
      await navigate({
        to: '/app/finance/invoices',
        search: { panel: 'invoice', id: res.invoice.id },
      });
    },
  });
  const editable = capable(quote, 'edit', quote.status === 'draft' && can(Permissions.quoteUpdate));
  const canConvert = capable(
    quote,
    'convert',
    quote.status === 'accepted' &&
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
      <ActionRow>
        <DownloadButton label={t('finance.quotes.pdf')} fetch={() => quotePdf(quote.id)} />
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
              dialog.ask({
                title: t('finance.quotes.deleteConfirm'),
                confirmLabel: t('common.delete'),
                destructive: true,
                success: t('finance.deleted'),
                run: async () => {
                  await deleteQuote(quote.id);
                  await client.invalidateQueries({ queryKey: financeKeys.list('quotes') });
                },
                onDone: onDeleted,
              })
            }
          >
            {t('common.delete')}
          </Button>
        )}
      </ActionRow>
      {move.isError && <ProblemAlert error={move.error} />}
      {convert.isError && <ProblemAlert error={convert.error} />}
      <DocHeader
        doc={quote}
        extra={[
          {
            label: t('finance.quotes.validUntil'),
            value: formatDate(quote.valid_until, i18n.language),
          },
        ]}
      />
      <LinesTable lines={quote.lines} />
      <TotalsView totals={quote.totals} title={t('finance.totals.saved')} />
      {quote.notes && <p className="whitespace-pre-line text-sm text-tertiary">{quote.notes}</p>}
      {dialog.element}
    </div>
  );
}
