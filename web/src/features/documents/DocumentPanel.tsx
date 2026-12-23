import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Archive, Edit01, UploadCloud02 } from '@untitledui/icons';
import { useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import {
  documentArn,
  getDocument,
  listSignatories,
  listVersions,
  publishVersion,
  updateDocument,
} from '../../api/documents';
import type { DocumentVersion, MemberDocument, Signatory } from '../../api/documentTypes';
import { uploadFile } from '../../api/files';
import { ProblemAlert } from '../../app/ProblemAlert';
import { ActionBar } from '../../components/ActionBar';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { FileButton } from '../../components/FileButton';
import { FileUpload } from '../../components/form/FileUpload';
import { FormModal } from '../../components/form/FormModal';
import { TextAreaField, ToggleField } from '../../components/form/fields';
import { useFormValues } from '../../components/form/formValues';
import { useFormSave } from '../../components/form/useFormSave';
import { Notice } from '../../components/Notice';
import { useConfirm } from '../../components/overlay/ConfirmDialog';
import { DocModal } from '../../components/overlay/DocModal';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { PanelSection } from '../../components/PanelSection';
import { StatusBadge } from '../../components/StatusBadge';
import { Tabs, tabPanelProps } from '../../components/Tabs';
import { formatDateTime } from '../../lib/dates';
import { usePagedList } from '../../lib/usePagedList';
import { useItemModal } from '../admin/overlays';
import { documentKeys } from './queries';

/** Largest PDF accepted by the members service. */
const MAX_BYTES = 8 * 1024 * 1024;

/** Document details: `?panel=document&id=<id>`. */
export function useDocumentPanel() {
  return useRouteOverlay('document', { param: 'panel' });
}

/** Details of a document: rules, versions and who signed. */
export function DocumentPanel({ onEdit }: { onEdit: (id: string) => void }) {
  const { t } = useTranslation();
  const panel = useDocumentPanel();
  return (
    <DocModal
      panel={panel}
      queryKey={documentKeys.detail}
      load={getDocument}
      title={(d) => d?.title ?? t('admin.sections.documents')}
      status={(d) =>
        d.archived_at ? (
          <StatusBadge>{t('documents.archived')}</StatusBadge>
        ) : (
          t(d.blocking ? 'documents.blocking' : 'documents.optional')
        )
      }
    >
      {(doc) => <DocumentDetails doc={doc} onEdit={() => onEdit(doc.id)} />}
    </DocModal>
  );
}

function DocumentDetails({ doc, onEdit }: { doc: MemberDocument; onEdit: () => void }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const confirm = useConfirm();
  const publish = useItemModal('document-version');
  const archive = useMutation({
    mutationFn: (archived: boolean) => updateDocument(doc.id, { archived }),
    onSuccess: () => client.invalidateQueries({ queryKey: documentKeys.all }),
  });
  const archived = Boolean(doc.archived_at);
  return (
    <div className="flex flex-col gap-6">
      <ActionBar>
        {!archived && (
          <Button
            size="sm"
            iconLeading={UploadCloud02}
            onPress={() => publish.open({ item: doc.id })}
          >
            {t('documents.publish.open')}
          </Button>
        )}
        <Button size="sm" color="secondary" iconLeading={Edit01} onPress={onEdit}>
          {t('common.edit')}
        </Button>
        <Button
          size="sm"
          color="secondary"
          iconLeading={Archive}
          isLoading={archive.isPending}
          onPress={async () => {
            const ok =
              archived ||
              (await confirm({
                title: t('documents.archive'),
                description: t('documents.archiveConfirm'),
                confirmLabel: t('documents.archive'),
              }));
            if (ok) archive.mutate(!archived);
          }}
        >
          {t(archived ? 'documents.restore' : 'documents.archive')}
        </Button>
      </ActionBar>
      {archive.isError && <ProblemAlert error={archive.error} />}
      {doc.current ? (
        <>
          <Signatories doc={doc} />
          <Versions doc={doc} />
        </>
      ) : (
        <Notice>{t('documents.publish.first')}</Notice>
      )}
      {publish.isOpen && !archived && <PublishModal doc={doc} onClose={publish.close} />}
    </div>
  );
}

type State = 'missing' | 'signed';

function Signatories({ doc }: { doc: MemberDocument }) {
  const { t, i18n } = useTranslation();
  const prefix = useId();
  const [state, setState] = useState<State>('missing');
  const list = usePagedList(
    [...documentKeys.detail(doc.id), 'signatories'],
    { id: doc.id, state },
    listSignatories,
  );
  const columns: Column<Signatory>[] = [
    {
      id: 'member',
      header: t('documents.fields.member'),
      isRowHeader: true,
      cell: (s) => s.display_name,
    },
    {
      id: 'signature',
      header: t('documents.fields.signature'),
      cell: (s) =>
        s.signature
          ? t('documents.signedOn', {
              version: s.signature.version,
              date: formatDateTime(s.signature.signed_at, i18n.language),
            })
          : t('documents.never'),
    },
    {
      id: 'file',
      header: t('documents.fields.file'),
      hideBelow: 'sm',
      cell: (s) =>
        s.signature?.file_id && (
          <FileButton id={s.signature.file_id} label={t('documents.signedPdf')} />
        ),
    },
  ];
  return (
    <PanelSection title={t('documents.signatures')}>
      <Tabs
        label={t('documents.signatures')}
        idPrefix={prefix}
        value={state}
        onChange={setState}
        tabs={[
          { key: 'missing', label: t('documents.missing', { n: doc.progress?.missing ?? 0 }) },
          { key: 'signed', label: t('documents.signedBy', { n: doc.progress?.signed ?? 0 }) },
        ]}
      />
      <div {...tabPanelProps(prefix, state)} className="outline-hidden">
        <DataTable
          {...list}
          label={t('documents.signatures')}
          columns={columns}
          getRowId={(s) => s.member_id}
        />
      </div>
    </PanelSection>
  );
}

function Versions({ doc }: { doc: MemberDocument }) {
  const { t, i18n } = useTranslation();
  const list = usePagedList([...documentKeys.detail(doc.id), 'versions'], {}, (page, signal) =>
    listVersions(doc.id, page, signal),
  );
  const columns: Column<DocumentVersion>[] = [
    {
      id: 'number',
      header: t('documents.fields.version'),
      isRowHeader: true,
      cell: (v) =>
        t('documents.publishedOn', {
          number: v.number,
          date: formatDateTime(v.published_at, i18n.language),
        }),
    },
    {
      id: 'note',
      header: t('documents.fields.note'),
      hideBelow: 'sm',
      cell: (v) => v.change_note || '—',
    },
    {
      id: 'resign',
      header: t('documents.fields.resign'),
      hideBelow: 'sm',
      cell: (v) => t(v.requires_signature ? 'documents.resign' : 'documents.keep'),
    },
    {
      id: 'file',
      header: t('documents.fields.file'),
      cell: (v) => <FileButton id={v.file_id} label={t('documents.read')} />,
    },
  ];
  return (
    <PanelSection title={t('documents.versions')}>
      <DataTable
        {...list}
        label={t('documents.versions')}
        columns={columns}
        getRowId={(v) => v.id}
      />
    </PanelSection>
  );
}

function PublishModal({ doc, onClose }: { doc: MemberDocument; onClose: () => void }) {
  const { t } = useTranslation();
  const first = !doc.current;
  const [v, set] = useFormValues({ file: null as File | null, note: '', resign: true });
  const { errors, modal } = useFormSave({
    validate: () => {
      const file = !v.file ? 'required' : v.file.size > MAX_BYTES ? 'file_size' : undefined;
      return { input: v, errors: file ? { file_id: file } : {} };
    },
    save: async ({ file, note, resign }) => {
      if (!file) throw new Error('no file');
      const stored = await uploadFile(file, { owner: documentArn(doc.id), purpose: 'document' });
      return publishVersion(doc.id, {
        file_id: stored.id,
        change_note: note.trim(),
        requires_signature: first || resign,
      });
    },
    invalidate: [documentKeys.all],
    success: t('documents.publish.done'),
    onSaved: onClose,
  });
  return (
    <FormModal
      {...modal}
      onClose={onClose}
      title={t('documents.publish.title', { number: (doc.current?.number ?? 0) + 1 })}
      description={t('documents.publish.lead')}
      submitLabel={t('documents.publish.submit')}
    >
      <FileUpload
        label={t('documents.publish.file')}
        accept={['application/pdf']}
        hint={t('documents.publish.fileHint')}
        value={v.file}
        onChange={(file) => set({ file })}
        error={errors.file_id}
      />
      {!first && (
        <>
          <TextAreaField
            label={t('documents.publish.note')}
            hint={t('documents.publish.noteHint')}
            rows={3}
            maxLength={1000}
            value={v.note}
            onChange={(note) => set({ note })}
            error={errors.change_note}
          />
          <ToggleField
            label={t('documents.publish.resign')}
            hint={t('documents.publish.resignHint')}
            checked={v.resign}
            onChange={(resign) => set({ resign })}
          />
        </>
      )}
    </FormModal>
  );
}
