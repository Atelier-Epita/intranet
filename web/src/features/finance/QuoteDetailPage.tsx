import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Link, useNavigate } from '@tanstack/react-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import {
  changeQuoteStatus,
  convertQuote,
  deleteQuote,
  getQuote,
  quotePdf,
  updateQuote,
} from '../../api/finance';
import type { Quote, QuoteInput, QuoteStatus } from '../../api/financeTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { ConfirmAction } from '../../components/ConfirmAction';
import { formatDate } from '../../lib/dates';
import { serverFieldErrors } from '../../lib/forms';
import { Permissions } from '../../lib/permissions';
import { capable } from './access';
import { DownloadButton, StatusBadge } from './common';
import { DocHeader } from './DocHeader';
import { DocumentForm } from './DocumentForm';
import { docValues } from './docForm';
import { LinesTable } from './LinesTable';
import { financeKeys, QUOTE_TRANSITIONS } from './queries';
import { TotalsView } from './TotalsView';

/** Quote: draft editor, status transitions, PDF and conversion to an invoice. */
export function QuoteDetailPage({ id }: { id: string }) {
  const { t } = useTranslation();
  const query = useQuery({
    queryKey: financeKeys.detail('quotes', id),
    queryFn: ({ signal }) => getQuote(id, signal),
  });
  return (
    <section aria-labelledby="quote-title">
      <p>
        <Link to="/app/finances/devis">{t('finance.backToList')}</Link>
      </p>
      <QueryState query={query} lines={8}>
        {(q) => <QuoteView key={q.version} quote={q} />}
      </QueryState>
    </section>
  );
}

function QuoteView({ quote }: { quote: Quote }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const navigate = useNavigate();
  const [initial] = useState(() => docValues(quote, i18n.language));
  const refresh = (q: Quote) => {
    client.setQueryData(financeKeys.detail('quotes', q.id), q);
    void client.invalidateQueries({ queryKey: financeKeys.list('quotes') });
  };
  const save = useMutation({
    mutationFn: (input: QuoteInput) => updateQuote(quote.id, input),
    onSuccess: refresh,
  });
  const move = useMutation({
    mutationFn: (status: QuoteStatus) => changeQuoteStatus(quote.id, status),
    onSuccess: refresh,
  });
  const convert = useMutation({
    mutationFn: () => convertQuote(quote.id),
    onSuccess: async (res) => {
      refresh(res.quote);
      await navigate({
        to: '/app/finances/factures/$invoiceId',
        params: { invoiceId: res.invoice.id },
      });
    },
  });
  const remove = useMutation({
    mutationFn: () => deleteQuote(quote.id),
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: financeKeys.list('quotes') });
      await navigate({ to: '/app/finances/devis' });
    },
  });
  const editable = capable(
    quote,
    'edit',
    quote.status === 'brouillon' && can(Permissions.quoteUpdate),
  );
  const canConvert = capable(
    quote,
    'convert',
    quote.status === 'accepte' &&
      !quote.invoice_id &&
      can(Permissions.quoteUpdate) &&
      can(Permissions.invoiceCreate),
  );

  return (
    <>
      <div className="page-header">
        <h2 id="quote-title">
          {t('finance.quotes.title', { number: quote.number || t('finance.quotes.draftNumber') })}
        </h2>
        <StatusBadge kind="quote" status={quote.status} />
      </div>
      <DocHeader doc={quote} />
      <p className="muted">
        {t('finance.quotes.validUntil')} : {formatDate(quote.valid_until, i18n.language)}
      </p>
      <div className="actions">
        <DownloadButton label={t('finance.quotes.pdf')} fetch={() => quotePdf(quote.id)} />
        {capable(quote, 'change_status', can(Permissions.quoteUpdate)) &&
          QUOTE_TRANSITIONS[quote.status].map((s) => (
            <button
              key={s}
              type="button"
              className="button"
              disabled={move.isPending}
              onClick={() => move.mutate(s)}
            >
              {t(`finance.quotes.moveTo.${s}`)}
            </button>
          ))}
        {canConvert && (
          <button
            type="button"
            className="button button-primary"
            disabled={convert.isPending}
            onClick={() => convert.mutate()}
          >
            {t('finance.quotes.convert')}
          </button>
        )}
        {quote.invoice_id && (
          <Link to="/app/finances/factures/$invoiceId" params={{ invoiceId: quote.invoice_id }}>
            {t('finance.quotes.seeInvoice')}
          </Link>
        )}
        {capable(quote, 'delete', quote.status === 'brouillon' && can(Permissions.quoteDelete)) && (
          <ConfirmAction
            danger
            label={t('common.delete')}
            message={t('finance.quotes.deleteConfirm')}
            onConfirm={() => remove.mutateAsync()}
          />
        )}
      </div>
      {[move, convert, remove].map((m, i) =>
        // biome-ignore lint/suspicious/noArrayIndexKey: fixed list of mutations
        m.isError ? <ProblemAlert key={i} error={m.error} /> : null,
      )}
      {editable ? (
        <DocumentForm
          kind="quote"
          initial={initial}
          siteLocked
          serverErrors={serverFieldErrors(save.error)}
          pending={save.isPending}
          error={save.error}
          onSubmit={(input) => save.mutate({ ...(input as QuoteInput), site_id: quote.site_id })}
        />
      ) : (
        <LinesTable lines={quote.lines} />
      )}
      <TotalsView totals={quote.totals} title={t('finance.totals.saved')} />
    </>
  );
}
