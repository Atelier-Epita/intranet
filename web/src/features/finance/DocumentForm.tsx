import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { type InvoiceInput, OPERATION_CATEGORIES, type QuoteInput } from '../../api/financeTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { Field } from '../../components/Field';
import { ProjectPicker } from '../projects/ProjectPicker';
import { SiteSelect } from './common';
import { type DocKind, type DocValues, docInput } from './docForm';
import { LineEditor } from './LineEditor';
import { PartyPicker } from './PartyPicker';

export interface DocumentFormProps {
  kind: DocKind;
  initial: DocValues;
  /** Server field errors of the last save. */
  serverErrors?: Record<string, string>;
  pending: boolean;
  error: unknown;
  onSubmit: (input: QuoteInput | InvoiceInput) => void;
  /** The site cannot change once the document exists. */
  siteLocked?: boolean;
}

/** Editor of a draft quote or invoice: header fields, lines and live totals. */
export function DocumentForm(props: DocumentFormProps) {
  const { kind, initial, serverErrors = {}, pending, error, onSubmit, siteLocked } = props;
  const { t } = useTranslation();
  const [v, setV] = useState(initial);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const all = { ...serverErrors, ...errors };
  const set = <K extends keyof DocValues>(key: K, value: DocValues[K]) =>
    setV((cur) => ({ ...cur, [key]: value }));

  function submit(e: FormEvent) {
    e.preventDefault();
    const { input, errors: found } = docInput(kind, v);
    setErrors(found);
    if (input) onSubmit(input);
  }

  const input = (key: keyof DocValues, label: string, extra: object = {}) => (
    <Field name={key} label={label} error={all[key]}>
      {(a11y) => (
        <input
          {...a11y}
          {...extra}
          className="input"
          value={v[key] as string}
          onChange={(e) => set(key, e.target.value)}
        />
      )}
    </Field>
  );

  return (
    <form noValidate onSubmit={submit}>
      <div className="form-grid">
        {siteLocked ? null : (
          <SiteSelect
            value={v.site_id}
            onChange={(s) => set('site_id', s)}
            required
            error={all.site_id}
          />
        )}
        <Field name="customer_id" label={t('finance.fields.customer')} error={all.customer_id}>
          {(a11y) => (
            <PartyPicker
              {...a11y}
              party="customers"
              value={v.customer_id}
              onChange={(id) => set('customer_id', id)}
            />
          )}
        </Field>
        <Field name="project_id" label={t('finance.fields.project')} error={all.project_id}>
          {(a11y) => (
            <ProjectPicker
              {...a11y}
              site={v.site_id || undefined}
              value={v.project_id}
              onChange={(id) => set('project_id', id)}
            />
          )}
        </Field>
        {input('subject', t('finance.fields.subject'), { maxLength: 300 })}
        {kind === 'quote' && input('valid_until', t('finance.quotes.validUntil'), { type: 'date' })}
        {kind === 'invoice' && (
          <>
            {input('service_date', t('finance.invoices.serviceDate'), { type: 'date' })}
            <Field name="operation_category" label={t('finance.invoices.category')}>
              {(a11y) => (
                <select
                  {...a11y}
                  className="input"
                  value={v.operation_category}
                  onChange={(e) =>
                    set('operation_category', e.target.value as DocValues['operation_category'])
                  }
                >
                  {OPERATION_CATEGORIES.map((c) => (
                    <option key={c} value={c}>
                      {t(`finance.invoices.categories.${c}`)}
                    </option>
                  ))}
                </select>
              )}
            </Field>
            {input('payment_terms_days', t('finance.parties.fields.payment_terms_days'), {
              inputMode: 'numeric',
            })}
          </>
        )}
      </div>
      <LineEditor rows={v.rows} onChange={(rows) => set('rows', rows)} errors={all} />
      {kind === 'invoice' &&
        input('vat_exemption_reason', t('finance.invoices.exemption'), { maxLength: 300 })}
      <Field name="notes" label={t('finance.fields.notes')}>
        {(a11y) => (
          <textarea
            {...a11y}
            className="input"
            rows={3}
            value={v.notes}
            onChange={(e) => set('notes', e.target.value)}
          />
        )}
      </Field>
      {error ? <ProblemAlert error={error} /> : null}
      <p className="muted hint">{t('finance.totals.serverNote')}</p>
      <div className="actions">
        <button type="submit" className="button button-primary" disabled={pending}>
          {t('finance.saveDraft')}
        </button>
      </div>
    </form>
  );
}
