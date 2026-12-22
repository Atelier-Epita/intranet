import { useTranslation } from 'react-i18next';
import { productsApi } from '../../api/projects';
import type { Product, ProductInput, Project } from '../../api/projectTypes';
import type { Column } from '../../components/data-table/DataTable';
import { TextAreaField, TextInput } from '../../components/form/fields';
import { capable } from './queries';
import { SubTable } from './SubTable';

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

/** Progress bar of a product (done / total). */
function Progress({ product: p }: { product: Product }) {
  const { t } = useTranslation();
  const percent =
    p.quantity > 0 ? Math.min(100, Math.round((p.done_quantity / p.quantity) * 100)) : 0;
  return (
    <div className="flex min-w-32 items-center gap-2">
      <div
        role="progressbar"
        aria-label={p.name}
        aria-valuemin={0}
        aria-valuemax={p.quantity}
        aria-valuenow={p.done_quantity}
        className="h-2 flex-1 overflow-hidden rounded-full bg-tertiary"
      >
        <div className="h-full rounded-full bg-brand-solid" style={{ width: `${percent}%` }} />
      </div>
      <span className="whitespace-nowrap text-tertiary text-xs">
        {t('projects.products.progress', { done: p.done_quantity, total: p.quantity })}
      </span>
    </div>
  );
}

/** Products to make for a project, with their progress. */
export function ProductsTab({ project }: { project: Project }) {
  const { t } = useTranslation();

  const columns: Column<Product>[] = [
    {
      id: 'name',
      header: t('projects.products.name'),
      isRowHeader: true,
      cell: (p) => (
        <span className="whitespace-normal break-words">
          {p.name}
          {p.notes && <span className="block font-normal text-tertiary text-xs">{p.notes}</span>}
        </span>
      ),
    },
    { id: 'progress', header: t('projects.products.done'), cell: (p) => <Progress product={p} /> },
  ];

  return (
    <section aria-labelledby="products-title">
      <SubTable
        project={project}
        kind="products"
        texts="products"
        api={productsApi}
        modal="project-product"
        title={t('projects.tabs.products')}
        titleId="products-title"
        editable={capable(project, 'edit_needs')}
        columns={columns}
        nameOf={(p) => p.name}
        valuesOf={valuesOf}
        validate={productInput}
        form={(v, set, errors) => (
          <>
            <TextInput
              label={t('projects.products.name')}
              value={v.name}
              onChange={(name) => set({ name })}
              maxLength={200}
              error={errors.name}
              isRequired
            />
            <div className="grid @md:grid-cols-2 gap-4">
              <TextInput
                label={t('projects.products.quantity')}
                type="number"
                inputMode="numeric"
                value={v.quantity}
                onChange={(quantity) => set({ quantity })}
                error={errors.quantity}
              />
              <TextInput
                label={t('projects.products.done')}
                type="number"
                inputMode="numeric"
                value={v.done_quantity}
                onChange={(done_quantity) => set({ done_quantity })}
                error={errors.done_quantity}
              />
            </div>
            <TextAreaField
              label={t('projects.products.notes')}
              value={v.notes}
              onChange={(notes) => set({ notes })}
              rows={2}
              maxLength={2000}
              error={errors.notes}
            />
          </>
        )}
      />
    </section>
  );
}
