import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { productsApi } from '../../api/projects';
import type { Product, ProductInput, Project } from '../../api/projectTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { ConfirmAction } from '../../components/ConfirmAction';
import { Field } from '../../components/Field';
import { Pagination } from '../../components/Pagination';
import { capable } from './queries';
import { useSubList } from './useSubList';

export interface ProductValues {
  name: string;
  quantity: string;
  done_quantity: string;
  notes: string;
}

/** Validates product form values and builds the input. */
export function productInput(v: ProductValues): {
  input?: ProductInput;
  errors: Record<string, string>;
} {
  const errors: Record<string, string> = {};
  const quantity = Number(v.quantity);
  const done = Number(v.done_quantity || '0');
  if (!v.name.trim()) errors.name = 'required';
  if (!Number.isInteger(quantity) || quantity < 1) errors.quantity = 'invalid';
  if (!Number.isInteger(done) || done < 0 || done > quantity) errors.done_quantity = 'invalid';
  if (v.notes.length > 2000) errors.notes = 'max';
  if (Object.keys(errors).length > 0) return { errors };
  return {
    errors,
    input: { name: v.name.trim(), quantity, done_quantity: done, notes: v.notes.trim() },
  };
}

const valuesOf = (p?: Product): ProductValues => ({
  name: p?.name ?? '',
  quantity: p ? String(p.quantity) : '1',
  done_quantity: p ? String(p.done_quantity) : '0',
  notes: p?.notes ?? '',
});

/** Products to make for a project, with their progress. */
export function ProductsTab({ project }: { project: Project }) {
  const { t } = useTranslation();
  const list = useSubList(project.id, 'products', productsApi);
  const editable = capable(project, 'edit_needs');
  const current = list.query.data?.items.find((p) => p.id === list.editing);

  return (
    <section aria-labelledby="products-title">
      <div className="page-header">
        <h2 id="products-title">{t('projects.tabs.products')}</h2>
        {editable && list.editing === null && (
          <button type="button" className="button" onClick={() => list.edit('new')}>
            {t('projects.products.add')}
          </button>
        )}
      </div>
      {list.editing !== null && (
        <ProductForm
          key={list.editing}
          initial={valuesOf(current)}
          errors={list.errors}
          pending={list.save.isPending}
          error={list.save.error}
          onCancel={() => list.edit(null)}
          onSubmit={(input) => list.save.mutate({ id: current?.id, input })}
          onInvalid={list.setErrors}
        />
      )}
      {list.remove.isError && <ProblemAlert error={list.remove.error} />}
      <QueryState query={list.query}>
        {(page) =>
          page.items.length === 0 ? (
            <p className="muted">{t('projects.products.empty')}</p>
          ) : (
            <>
              <ul className="list-plain">
                {page.items.map((p) => (
                  <li key={p.id}>
                    <span>
                      {p.name}{' '}
                      <span className="muted">
                        {t('projects.products.progress', {
                          done: p.done_quantity,
                          total: p.quantity,
                        })}
                      </span>
                      {p.notes && <span className="muted hint"> — {p.notes}</span>}
                    </span>
                    <span className="actions">
                      <progress max={p.quantity} value={p.done_quantity} aria-label={p.name} />
                      {editable && (
                        <>
                          <button
                            type="button"
                            className="button button-small"
                            aria-label={t('projects.editOne', { name: p.name })}
                            onClick={() => list.edit(p.id)}
                          >
                            {t('common.edit')}
                          </button>
                          <ConfirmAction
                            danger
                            label={t('common.remove')}
                            message={t('projects.removeConfirm', { name: p.name })}
                            onConfirm={() => list.remove.mutateAsync(p.id)}
                          />
                        </>
                      )}
                    </span>
                  </li>
                ))}
              </ul>
              <Pagination {...list.pager.props(page.next_cursor)} />
            </>
          )
        }
      </QueryState>
    </section>
  );
}

interface ProductFormProps {
  initial: ProductValues;
  errors: Record<string, string>;
  pending: boolean;
  error: unknown;
  onSubmit: (input: ProductInput) => void;
  onInvalid: (errors: Record<string, string>) => void;
  onCancel: () => void;
}

function ProductForm(props: ProductFormProps) {
  const { initial, errors, pending, error, onSubmit, onInvalid, onCancel } = props;
  const { t } = useTranslation();
  const [v, setV] = useState(initial);
  const set = (key: keyof ProductValues, value: string) => setV({ ...v, [key]: value });
  function submit(e: FormEvent) {
    e.preventDefault();
    const { input, errors: found } = productInput(v);
    if (input) onSubmit(input);
    else onInvalid(found);
  }
  return (
    <form noValidate onSubmit={submit} className="section form-grid">
      <Field name="name" label={t('projects.products.name')} error={errors.name} required>
        {(a11y) => (
          <input
            {...a11y}
            className="input"
            maxLength={200}
            value={v.name}
            onChange={(e) => set('name', e.target.value)}
          />
        )}
      </Field>
      <Field name="quantity" label={t('projects.products.quantity')} error={errors.quantity}>
        {(a11y) => (
          <input
            {...a11y}
            className="input"
            type="number"
            min={1}
            value={v.quantity}
            onChange={(e) => set('quantity', e.target.value)}
          />
        )}
      </Field>
      <Field name="done_quantity" label={t('projects.products.done')} error={errors.done_quantity}>
        {(a11y) => (
          <input
            {...a11y}
            className="input"
            type="number"
            min={0}
            value={v.done_quantity}
            onChange={(e) => set('done_quantity', e.target.value)}
          />
        )}
      </Field>
      <Field name="notes" label={t('projects.products.notes')} error={errors.notes}>
        {(a11y) => (
          <textarea
            {...a11y}
            className="input"
            rows={2}
            maxLength={2000}
            value={v.notes}
            onChange={(e) => set('notes', e.target.value)}
          />
        )}
      </Field>
      {error ? <ProblemAlert error={error} /> : null}
      <div className="actions">
        <button type="submit" className="button button-primary" disabled={pending}>
          {t('common.save')}
        </button>
        <button type="button" className="button" onClick={onCancel}>
          {t('confirm.cancel')}
        </button>
      </div>
    </form>
  );
}
