import { useTranslation } from 'react-i18next';
import {
  createInvoice,
  createQuote,
  getInvoice,
  getQuote,
  previewInvoice,
  previewQuote,
  updateInvoice,
  updateQuote,
} from '../../api/finance';
import {
  type Invoice,
  OPERATION_CATEGORIES,
  type Quote,
  type QuoteInput,
} from '../../api/financeTypes';
import { useSession } from '../../app/SessionContext';
import { DateField } from '../../components/form/DateField';
import { FormModal } from '../../components/form/FormModal';
import { SelectField, TextAreaField, TextInput } from '../../components/form/fields';
import { bindFields, useFormValues } from '../../components/form/formValues';
import { LoadedForm } from '../../components/form/LoadedForm';
import { useFormSave } from '../../components/form/useFormSave';
import { centsToInput } from '../../lib/money';
import { Permissions } from '../../lib/permissions';
import { SiteField } from '../common/SiteField';
import { ProjectPicker } from '../projects/ProjectPicker';
import { catalogPrice } from '../sales/orderForm';
import { ProductPicker } from '../sales/pickers';
import type { EditorProps } from './DocumentListPage';
import { type DocKind, docInput, docValues } from './docForm';
import { LineEditor } from './LineEditor';
import { PreviewButton } from './PreviewButton';
import { PartyPicker } from './pickers';
import { financeKeys } from './queries';
import { useStoreDoc } from './useStoreDoc';

export interface DocumentEditorModalProps extends EditorProps {
  kind: DocKind;
}

/** Large modal editing a draft quote or invoice: header fields, lines and live totals. */
export function DocumentEditorModal({ id, ...props }: DocumentEditorModalProps) {
  const { t } = useTranslation();
  return (
    <LoadedForm<Quote | Invoice>
      id={id}
      queryKey={(docId) => financeKeys.detail(`${props.kind}s`, docId)}
      load={props.kind === 'quote' ? getQuote : getInvoice}
      onClose={props.onClose}
      title={t('common.edit')}
      size="xl"
      lines={8}
    >
      {(doc) => <EditorForm doc={doc} {...props} />}
    </LoadedForm>
  );
}

function EditorForm({
  kind,
  doc,
  onClose,
  onCreated,
}: Omit<DocumentEditorModalProps, 'id'> & { doc?: Quote | Invoice }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const store = useStoreDoc(`${kind}s`);
  const [v, set] = useFormValues(() => docValues(doc, i18n.language));
  const { check, errors, modal } = useFormSave({
    validate: () => docInput(kind, doc ? { ...v, site_id: doc.site_id } : v),
    save: (input): Promise<Quote | Invoice> => {
      if (kind === 'quote') {
        return doc ? updateQuote(doc.id, input as QuoteInput) : createQuote(input as QuoteInput);
      }
      return doc ? updateInvoice(doc.id, input) : createInvoice(input);
    },
    onSaved: (saved) => {
      void store(saved);
      if (doc) onClose();
      else onCreated(saved);
    },
  });
  const field = bindFields(v, set, errors);

  return (
    <FormModal
      {...modal}
      onClose={onClose}
      title={t(`finance.${kind}s.${doc ? 'editTitle' : 'new'}`)}
      description={t('finance.totals.serverNote')}
      size="xl"
      submitLabel={t('finance.saveDraft')}
      actions={
        <PreviewButton
          prepare={check}
          fetch={(input) =>
            kind === 'quote' ? previewQuote(input as QuoteInput) : previewInvoice(input)
          }
        />
      }
    >
      <div className="grid @md:grid-cols-2 gap-4">
        {!doc && <SiteField defaultToMember {...field('site_id')} isRequired />}
        <PartyPicker
          party="customers"
          label={t('finance.fields.customer')}
          {...field('customer_id')}
        />
        <ProjectPicker
          label={t('finance.fields.project')}
          site={v.site_id || undefined}
          {...field('project_id')}
        />
        <TextInput label={t('finance.fields.subject')} maxLength={300} {...field('subject')} />
        {kind === 'quote' ? (
          <DateField label={t('finance.quotes.validUntil')} isRequired {...field('valid_until')} />
        ) : (
          <>
            <DateField label={t('finance.invoices.serviceDate')} {...field('service_date')} />
            <SelectField
              label={t('finance.invoices.category')}
              {...field('operation_category')}
              options={OPERATION_CATEGORIES.map((c) => ({
                id: c,
                label: t(`finance.invoices.categories.${c}`),
              }))}
            />
            <TextInput
              label={t('finance.parties.fields.payment_terms_days')}
              inputMode="numeric"
              {...field('payment_terms_days')}
            />
          </>
        )}
      </div>
      <LineEditor
        rows={v.rows}
        onChange={(rows) => set({ rows })}
        errors={errors}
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
          {...field('vat_exemption_reason')}
        />
      )}
      <TextAreaField label={t('finance.fields.notes')} rows={3} {...field('notes')} />
    </FormModal>
  );
}
