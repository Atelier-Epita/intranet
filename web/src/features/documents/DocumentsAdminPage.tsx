import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { createDocument, listDocuments, updateDocument } from '../../api/documents';
import type { DocumentInput, MemberDocument } from '../../api/documentTypes';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { FormModal } from '../../components/form/FormModal';
import { CheckboxField, TextInput, ToggleField } from '../../components/form/fields';
import { bindFields, useFormValues } from '../../components/form/formValues';
import { useFormSave } from '../../components/form/useFormSave';
import { StatusBadge } from '../../components/StatusBadge';
import { formatDate } from '../../lib/dates';
import { usePagedList } from '../../lib/usePagedList';
import { useUrlToggle } from '../../lib/useUrlFilters';
import { AdminHeader } from '../admin/AdminLayout';
import { useItemModal } from '../admin/overlays';
import { DocumentPanel, useDocumentPanel } from './DocumentPanel';
import { documentKeys } from './queries';

/** Documents the members sign (`/app/admin/documents`): list, creation and details. */
export function DocumentsAdminPage() {
  const { t, i18n } = useTranslation();
  const [archived, setArchived] = useUrlToggle('archived');
  const list = usePagedList(documentKeys.list, { archived: archived || undefined }, listDocuments);
  const panel = useDocumentPanel();
  const form = useItemModal('document');
  const edited = list.query.data?.items.find((d) => d.id === form.id);

  const columns: Column<MemberDocument>[] = [
    { id: 'title', header: t('documents.fields.title'), isRowHeader: true, cell: (d) => d.title },
    {
      id: 'version',
      header: t('documents.fields.version'),
      cell: (d) =>
        d.current ? (
          t('documents.publishedOn', {
            number: d.current.number,
            date: formatDate(d.current.published_at, i18n.language),
          })
        ) : (
          <StatusBadge>{t('documents.unpublished')}</StatusBadge>
        ),
    },
    {
      id: 'rule',
      header: t('documents.fields.rule'),
      hideBelow: 'sm',
      cell: (d) => t(d.blocking ? 'documents.blocking' : 'documents.optional'),
    },
  ];

  return (
    <section aria-labelledby="admin-documents-title" data-ui>
      <AdminHeader
        section="documents"
        actions={
          <Button iconLeading={Plus} onPress={() => form.open({ item: 'new' })}>
            {t('documents.add')}
          </Button>
        }
      />
      <div className="mb-4">
        <CheckboxField
          label={t('documents.showArchived')}
          checked={archived}
          onChange={setArchived}
        />
      </div>
      <DataTable
        {...list}
        label={t('admin.sections.documents')}
        columns={columns}
        getRowId={(d) => d.id}
        empty={<EmptyState compact title={t('documents.emptyAdmin')} />}
        onRowAction={(d) => panel.open({ id: d.id })}
      />
      <DocumentPanel onEdit={(id) => form.open({ item: id })} />
      {(form.id === 'new' || edited) && (
        <DocumentFormModal
          key={form.id}
          doc={edited}
          onClose={form.close}
          onCreated={(d) =>
            panel.open({ id: d.id, modal: undefined, item: undefined }, { replace: true })
          }
        />
      )}
    </section>
  );
}

function DocumentFormModal({
  doc,
  onClose,
  onCreated,
}: {
  doc?: MemberDocument;
  onClose: () => void;
  onCreated: (doc: MemberDocument) => void;
}) {
  const { t } = useTranslation();
  const [v, set] = useFormValues<DocumentInput>({
    title: doc?.title ?? '',
    blocking: doc?.blocking ?? true,
  });
  const { errors, modal } = useFormSave({
    validate: () => ({
      input: { title: v.title.trim(), blocking: v.blocking },
      errors: v.title.trim() ? {} : { title: 'required' },
    }),
    save: (input) => (doc ? updateDocument(doc.id, input) : createDocument(input)),
    invalidate: [documentKeys.all],
    onSaved: (saved) => (doc ? onClose() : onCreated(saved)),
  });
  const field = bindFields(v, set, errors);
  return (
    <FormModal {...modal} onClose={onClose} title={t(doc ? 'documents.edit' : 'documents.add')}>
      <TextInput
        label={t('documents.fields.title')}
        placeholder={t('documents.titlePlaceholder')}
        maxLength={160}
        isRequired
        {...field('title')}
      />
      <ToggleField
        label={t('documents.blocking')}
        hint={t('documents.blockingHint')}
        checked={v.blocking}
        onChange={(blocking) => set({ blocking })}
      />
    </FormModal>
  );
}
