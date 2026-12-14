import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import {
  createInvoice,
  createQuote,
  getInvoice,
  getQuote,
  updateInvoice,
  updateQuote,
} from '../../api/finance';
import {
  type Invoice,
  type InvoiceInput,
  OPERATION_CATEGORIES,
  type OperationCategory,
  type Quote,
  type QuoteInput,
} from '../../api/financeTypes';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { DateField } from '../../components/form/DateField';
import { mergeFieldErrors } from '../../components/form/errors';
import { FormModal } from '../../components/form/FormModal';
import { SelectField, TextAreaField, TextInput } from '../../components/form/fields';
import { AppModal } from '../../components/overlay/AppModal';
import { toast } from '../../components/toast';
import { centsToInput } from '../../lib/money';
import { Permissions } from '../../lib/permissions';
import { ProjectPicker } from '../projects/ProjectPicker';
import { catalogPrice } from '../sales/orderForm';
import { ProductPicker } from '../sales/pickers';
import { type DocKind, type DocValues, docInput, docValues } from './docForm';
import { LineEditor } from './LineEditor';
import { PartyPicker } from './pickers';
import { financeKeys } from './queries';
import { SiteField } from './ui';

type Doc = Quote | Invoice;

export interface DocumentEditorModalProps {
  kind: DocKind;
  /** Draft to edit; undefined to create one. */
  id?: string;
  onClose: () => void;
  /** Called with the created draft (opens its slide-out). */
  onCreated: (doc: Doc) => void;
}

const LIST = { quote: 'quotes', invoice: 'invoices' } as const;

/** Large modal editing a draft quote or invoice: header fields, lines and live totals. */
export function DocumentEditorModal({ kind, id, onClose, onCreated }: DocumentEditorModalProps) {
  const { t } = useTranslation();
  const query = useQuery<Doc>({
    queryKey: financeKeys.detail(LIST[kind], id ?? ''),
    queryFn: ({ signal }) =>
      kind === 'quote' ? getQuote(id ?? '', signal) : getInvoice(id ?? '', signal),
    enabled: Boolean(id),
  });
  if (!id) return <EditorForm kind={kind} onClose={onClose} onCreated={onCreated} />;
  if (query.data) {
    return <EditorForm kind={kind} doc={query.data} onClose={onClose} onCreated={onCreated} />;
  }
  return (
    <AppModal isOpen onOpenChange={(o) => !o && onClose()} title={t('common.edit')} size="xl">
      <QueryState query={query} lines={8}>
        {() => null}
      </QueryState>
    </AppModal>
  );
}

function EditorForm({
  kind,
  doc,
  onClose,
  onCreated,
}: Omit<DocumentEditorModalProps, 'id'> & { doc?: Doc }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const [v, setV] = useState<DocValues>(() => docValues(doc, i18n.language));
  const [errors, setErrors] = useState<Record<string, string>>({});
  const set = <K extends keyof DocValues>(key: K, value: DocValues[K]) =>
    setV((cur) => ({ ...cur, [key]: value }));
  const save = useMutation({
    mutationFn: (input: QuoteInput | InvoiceInput): Promise<Doc> => {
      if (kind === 'quote') {
        return doc ? updateQuote(doc.id, input as QuoteInput) : createQuote(input as QuoteInput);
      }
      return doc ? updateInvoice(doc.id, input) : createInvoice(input);
    },
    onSuccess: (saved) => {
      client.setQueryData(financeKeys.detail(LIST[kind], saved.id), saved);
      void client.invalidateQueries({ queryKey: financeKeys.list(LIST[kind]) });
      toast.success(t('common.saved'));
      if (doc) onClose();
      else onCreated(saved);
    },
  });
  const all = mergeFieldErrors(errors, save.error);
  const title = doc
    ? t(kind === 'quote' ? 'finance.quotes.editTitle' : 'finance.invoices.editTitle')
    : t(kind === 'quote' ? 'finance.quotes.new' : 'finance.invoices.new');

  function submit() {
    const { input, errors: found } = docInput(kind, doc ? { ...v, site_id: doc.site_id } : v);
    setErrors(found);
    if (input) save.mutate(input);
  }

  return (
    <FormModal
      isOpen
      onOpenChange={(o) => !o && onClose()}
      title={title}
      description={t('finance.totals.serverNote')}
      size="xl"
      onSubmit={submit}
      isSubmitting={save.isPending}
      error={save.error}
      submitLabel={t('finance.saveDraft')}
    >
      <div className="grid gap-4 sm:grid-cols-2">
        {!doc && (
          <SiteField
            defaultToMember
            value={v.site_id}
            onChange={(s) => set('site_id', s)}
            isRequired
            error={all.site_id}
          />
        )}
        <PartyPicker
          party="customers"
          label={t('finance.fields.customer')}
          value={v.customer_id}
          onChange={(c) => set('customer_id', c)}
          error={all.customer_id}
        />
        <ProjectPicker
          label={t('finance.fields.project')}
          site={v.site_id || undefined}
          value={v.project_id}
          onChange={(p) => set('project_id', p)}
          error={all.project_id}
        />
        <TextInput
          label={t('finance.fields.subject')}
          maxLength={300}
          value={v.subject}
          onChange={(s) => set('subject', s)}
          error={all.subject}
        />
        {kind === 'quote' ? (
          <DateField
            label={t('finance.quotes.validUntil')}
            isRequired
            value={v.valid_until}
            onChange={(d) => set('valid_until', d)}
            error={all.valid_until}
          />
        ) : (
          <>
            <DateField
              label={t('finance.invoices.serviceDate')}
              value={v.service_date}
              onChange={(d) => set('service_date', d)}
              error={all.service_date}
            />
            <SelectField
              label={t('finance.invoices.category')}
              value={v.operation_category}
              onChange={(c) => set('operation_category', c as OperationCategory)}
              options={OPERATION_CATEGORIES.map((c) => ({
                id: c,
                label: t(`finance.invoices.categories.${c}`),
              }))}
            />
            <TextInput
              label={t('finance.parties.fields.payment_terms_days')}
              inputMode="numeric"
              value={v.payment_terms_days}
              onChange={(d) => set('payment_terms_days', d)}
              error={all.payment_terms_days}
            />
          </>
        )}
      </div>
      <LineEditor
        rows={v.rows}
        onChange={(rows) => set('rows', rows)}
        errors={all}
        extra={
          can(Permissions.salesProductRead)
            ? (row, update, i) => (
                <ProductPicker
                  aria-label={t('finance.lines.productSearch', { n: i + 1 })}
                  label={t('finance.lines.product')}
                  value={row.productId ?? ''}
                  activeOnly
                  bundles
                  onChange={(id, product) =>
                    update(
                      product
                        ? {
                            productId: id,
                            description: product.name,
                            unit: product.unit,
                            unitPrice: centsToInput(
                              catalogPrice(
                                product,
                                product.variants.find((x) => x.active)?.sku ?? '',
                              ),
                              i18n.language,
                            ),
                            vatRate: product.vat_rate_bp,
                          }
                        : { productId: id || undefined },
                    )
                  }
                />
              )
            : undefined
        }
      />
      {kind === 'invoice' && (
        <TextInput
          label={t('finance.invoices.exemption')}
          maxLength={300}
          value={v.vat_exemption_reason}
          onChange={(r) => set('vat_exemption_reason', r)}
          error={all.vat_exemption_reason}
        />
      )}
      <TextAreaField
        label={t('finance.fields.notes')}
        rows={3}
        value={v.notes}
        onChange={(n) => set('notes', n)}
      />
    </FormModal>
  );
}
