import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { Fragment, type ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import { type Column, DataTable, type DataTableProps } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { PageHeader } from '../../components/PageHeader';
import { type FinancePanel, NEW, useDocModal, useFinancePanel } from './overlays';

export interface EditorProps {
  /** Document to edit; undefined to create one. */
  id?: string;
  onClose: () => void;
  /** Called with the created document (opens its details). */
  onCreated: (doc: { id: string }) => void;
}

export interface DocumentListPageProps<T> {
  kind: Exclude<FinancePanel, 'received'>;
  canCreate: boolean;
  /** Scope switch, before the creation button. */
  scopes?: ReactNode;
  filters: ReactNode;
  columns: Column<T>[];
  list: Pick<DataTableProps<T>, 'query' | 'pagination' | 'sort' | 'onSortChange'>;
  /** Details modal of the kind. */
  panel: ReactNode;
  editor: (props: EditorProps) => ReactNode;
}

/** List of documents with their details (`?panel=`) and their editor modal (`?modal=`). */
export function DocumentListPage<T extends { id: string }>(props: DocumentListPageProps<T>) {
  const { kind, canCreate, scopes, filters, columns, list, editor } = props;
  const { t } = useTranslation();
  const panel = useFinancePanel(kind);
  const modal = useDocModal(`${kind}-edit`);
  const title = t(`finance.sections.${kind}s`);
  return (
    <section aria-labelledby={`${kind}s-title`} data-ui>
      <PageHeader
        titleId={`${kind}s-title`}
        title={title}
        actions={
          <>
            {scopes}
            {canCreate && (
              <Button iconLeading={Plus} size="md" onPress={() => modal.open({ doc: NEW })}>
                {t(`finance.${kind}s.new`)}
              </Button>
            )}
          </>
        }
      />
      {filters}
      <DataTable
        {...list}
        label={title}
        columns={columns}
        getRowId={(doc) => doc.id}
        empty={<EmptyState compact title={t(`finance.${kind}s.empty`)} />}
        onRowAction={(doc) => panel.open({ id: doc.id })}
      />
      {props.panel}
      {modal.isOpen && modal.id && (
        <Fragment key={modal.id}>
          {editor({
            id: modal.id === NEW ? undefined : modal.id,
            onClose: modal.close,
            onCreated: (doc) =>
              panel.open({ id: doc.id, modal: undefined, doc: undefined }, { replace: true }),
          })}
        </Fragment>
      )}
    </section>
  );
}
