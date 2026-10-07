import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Link, useNavigate } from '@tanstack/react-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createInvoice, createQuote } from '../../api/finance';
import type { InvoiceInput, QuoteInput } from '../../api/financeTypes';
import { serverFieldErrors } from '../../lib/forms';
import { DocumentForm } from './DocumentForm';
import { type DocKind, docValues } from './docForm';

const META = {
  quote: {
    list: '/app/finances/devis',
    detail: '/app/finances/devis/$quoteId',
    param: 'quoteId',
    list_key: 'quotes',
  },
  invoice: {
    list: '/app/finances/factures',
    detail: '/app/finances/factures/$invoiceId',
    param: 'invoiceId',
    list_key: 'invoices',
  },
} as const;

/** Creation of a draft quote or invoice; opens the new document once saved. */
export function NewDocumentPage({ kind }: { kind: DocKind }) {
  const { t, i18n } = useTranslation();
  const client = useQueryClient();
  const navigate = useNavigate();
  const meta = META[kind];
  const [initial] = useState(() => docValues(undefined, i18n.language));
  const save = useMutation({
    mutationFn: (input: QuoteInput | InvoiceInput): Promise<{ id: string }> =>
      kind === 'quote' ? createQuote(input as QuoteInput) : createInvoice(input as InvoiceInput),
    onSuccess: async (doc) => {
      await client.invalidateQueries({ queryKey: ['finance', meta.list_key] });
      await navigate({ to: meta.detail, params: { [meta.param]: doc.id } as never });
    },
  });
  return (
    <section aria-labelledby="new-doc-title">
      <p>
        <Link to={meta.list}>{t('finance.backToList')}</Link>
      </p>
      <h2 id="new-doc-title">{t(`finance.${kind === 'quote' ? 'quotes' : 'invoices'}.new`)}</h2>
      <DocumentForm
        kind={kind}
        initial={initial}
        serverErrors={serverFieldErrors(save.error)}
        pending={save.isPending}
        error={save.error}
        onSubmit={(input) => save.mutate(input)}
      />
    </section>
  );
}

/** New draft quote. */
export function QuoteEditorPage() {
  return <NewDocumentPage kind="quote" />;
}
