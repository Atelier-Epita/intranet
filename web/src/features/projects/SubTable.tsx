import { useMutation, useQueryClient } from '@tanstack/react-query';
import { type ReactNode, useState } from 'react';
import { useTranslation } from 'react-i18next';
import type { QueryValue } from '../../api/client';
import type { Project } from '../../api/projectTypes';
import type { Page, PageParams } from '../../api/types';
import { ProblemAlert } from '../../app/ProblemAlert';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { FormModal } from '../../components/form/FormModal';
import { useFormSave } from '../../components/form/useFormSave';
import { useConfirmDelete } from '../../components/overlay/ConfirmDialog';
import { SectionHeader } from '../../components/SectionHeader';
import { usePagedList } from '../../lib/usePagedList';
import { type SubFormModal, useSubForm } from './overlays';
import { projectKeys } from './queries';

type Filters = Record<string, QueryValue>;

/** CRUD functions of a project sub-collection. */
interface SubApi<T, I> {
  list: (id: string, filters: Filters & PageParams, signal?: AbortSignal) => Promise<Page<T>>;
  create: (id: string, input: I) => Promise<T>;
  update: (id: string, sub: string, input: I) => Promise<T>;
  remove: (id: string, sub: string) => Promise<void>;
}

export interface SubTableProps<T, V, I> {
  project: Project;
  /** Sub-collection key, for the cache. */
  kind: string;
  /** Group of the texts (`projects.<texts>.add`, `edit` and `empty`). */
  texts: 'needs' | 'products' | 'costs';
  api: SubApi<T, I>;
  modal: SubFormModal;
  title: string;
  titleId: string;
  /** Shows the add, edit and remove actions. */
  editable: boolean;
  columns: Column<T>[];
  /** Name of an item in the removal confirmation. */
  nameOf: (item: T) => string;
  filters?: Filters;
  /** Shown between the heading and the table. */
  children?: ReactNode;
  /** Form values of an item, or of a new one. */
  valuesOf: (item?: T) => V;
  /** Client validation: the input to send, or the field error codes. */
  validate: (values: V) => { input?: I; errors: Record<string, string> };
  form: SubFormProps<V>['children'];
}

/** Paginated table of a project sub-collection (needs, products, costs) with its form. */
export function SubTable<T extends { id: string }, V, I>({
  project,
  kind,
  texts,
  api,
  modal,
  title,
  titleId,
  editable,
  columns,
  nameOf,
  filters = {},
  children,
  valuesOf,
  validate,
  form,
}: SubTableProps<T, V, I>) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const confirmDelete = useConfirmDelete();
  const overlay = useSubForm(modal);
  const key = projectKeys.sub(project.id, kind);
  // The cost summary aggregates every sub-collection.
  const changed = [key, projectKeys.sub(project.id, 'costs')];
  const list = usePagedList(
    key,
    filters,
    (params, signal) => api.list(project.id, params, signal),
    { limit: null },
  );
  const remove = useMutation({
    mutationFn: (id: string) => api.remove(project.id, id),
    onSuccess: () => {
      for (const queryKey of changed) void client.invalidateQueries({ queryKey });
    },
  });
  const edited = list.query.data?.items.find((item) => item.id === overlay.id);
  const edit = (item: T) => overlay.open({ sub: item.id });

  async function onRemove(item: T) {
    const question = t('projects.removeConfirm', { name: nameOf(item) });
    if (await confirmDelete(question, undefined, t('common.remove'))) remove.mutate(item.id);
  }

  return (
    <>
      <SectionHeader
        title={title}
        titleId={titleId}
        addLabel={editable ? t(`projects.${texts}.add`) : undefined}
        onAdd={() => overlay.open({ sub: 'new' })}
      />
      {children}
      {remove.isError && <ProblemAlert error={remove.error} />}
      <DataTable
        {...list}
        label={title}
        columns={columns}
        getRowId={(item) => item.id}
        empty={<EmptyState compact title={t(`projects.${texts}.empty`)} />}
        onRowAction={editable ? edit : undefined}
        rowActions={
          editable
            ? (item) => [
                { id: 'edit', label: t('common.edit'), onAction: () => edit(item) },
                {
                  id: 'remove',
                  label: t('common.remove'),
                  destructive: true,
                  onAction: () => void onRemove(item),
                },
              ]
            : undefined
        }
      />
      {editable && overlay.isOpen && (overlay.id === 'new' || edited) && (
        <SubForm
          key={overlay.id}
          title={t(`projects.${texts}.${edited ? 'edit' : 'add'}`)}
          initial={valuesOf(edited)}
          validate={validate}
          save={(input) =>
            edited ? api.update(project.id, edited.id, input) : api.create(project.id, input)
          }
          invalidate={changed}
          onClose={overlay.close}
        >
          {form}
        </SubForm>
      )}
    </>
  );
}

interface SubFormProps<V> {
  title: string;
  initial: V;
  onClose: () => void;
  children: (
    values: V,
    set: (patch: Partial<V>) => void,
    errors: Record<string, string>,
  ) => ReactNode;
}

interface SubFormSave<V, I> {
  validate: SubTableProps<never, V, I>['validate'];
  save: (input: I) => Promise<unknown>;
  invalidate: (readonly string[])[];
}

function SubForm<V, I>({
  title,
  initial,
  validate,
  save,
  invalidate,
  onClose,
  children,
}: SubFormProps<V> & SubFormSave<V, I>) {
  const [values, setValues] = useState(initial);
  const { errors, modal } = useFormSave({
    validate: () => validate(values),
    save,
    invalidate,
    onSaved: onClose,
  });
  return (
    <FormModal {...modal} onClose={onClose} title={title}>
      {children(values, (patch) => setValues({ ...values, ...patch }), errors)}
    </FormModal>
  );
}
