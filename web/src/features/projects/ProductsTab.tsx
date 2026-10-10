import { useTranslation } from 'react-i18next';
import { productsApi } from '../../api/projects';
import type { Product, ProductInput, Project } from '../../api/projectTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { TextAreaField, TextInput } from '../../components/form/fields';
import { useSubForm } from './overlays';
import { capable } from './queries';
import { SectionHeader, SubFormModal, useEditRemoveActions } from './SubFormModal';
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
  const actions = useEditRemoveActions();
  const form = useSubForm('project-product');
  const list = useSubList(project.id, 'products', productsApi);
  const editable = capable(project, 'edit_needs');
  const items = list.query.data?.items;
  const editing = form.id && form.id !== 'new' ? items?.find((p) => p.id === form.id) : undefined;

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
      <SectionHeader
        title={t('projects.tabs.products')}
        titleId="products-title"
        addLabel={editable ? t('projects.products.add') : undefined}
        onAdd={() => form.open({ sub: 'new' })}
      />
      {list.remove.isError && <ProblemAlert error={list.remove.error} />}
      <DataTable
        label={t('projects.tabs.products')}
        columns={columns}
        rows={items}
        getRowId={(p) => p.id}
        isLoading={list.query.isPending}
        error={list.query.error}
        onRetry={() => list.query.refetch()}
        empty={<EmptyState compact title={t('projects.products.empty')} />}
        onRowAction={editable ? (p) => form.open({ sub: p.id }) : undefined}
        rowActions={
          editable
            ? (p) =>
                actions(
                  p.name,
                  () => form.open({ sub: p.id }),
                  () => list.remove.mutate(p.id),
                )
            : undefined
        }
        pagination={list.pager.props(list.query.data?.next_cursor)}
      />
      {editable && form.isOpen && (form.id === 'new' || editing) && (
        <SubFormModal
          key={form.id}
          projectId={project.id}
          kind="products"
          api={productsApi}
          itemId={editing?.id}
          title={editing ? t('projects.products.edit') : t('projects.products.add')}
          initial={valuesOf(editing)}
          validate={productInput}
          onClose={form.close}
        >
          {(v, set, errors) => (
            <>
              <TextInput
                label={t('projects.products.name')}
                value={v.name}
                onChange={(name) => set({ name })}
                maxLength={200}
                error={errors.name}
                isRequired
              />
              <div className="grid gap-4 sm:grid-cols-2">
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
        </SubFormModal>
      )}
    </section>
  );
}
