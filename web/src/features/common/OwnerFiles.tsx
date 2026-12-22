import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { useTranslation } from 'react-i18next';
import { deleteFile, fileUrl, listFiles, uploadFile } from '../../api/files';
import { ProblemAlert } from '../../app/ProblemAlert';
import { DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { FileUpload } from '../../components/form/FileUpload';
import { useConfirmDelete } from '../../components/overlay/ConfirmDialog';
import { toast } from '../../components/toast';
import { formatDateTime } from '../../lib/dates';
import { usePagedList } from '../../lib/usePagedList';

/** Human readable size of a file. */
export function formatSize(bytes: number, lang: string): string {
  const units = ['B', 'KB', 'MB', 'GB'];
  let value = bytes;
  let unit = 0;
  while (value >= 1024 && unit < units.length - 1) {
    value /= 1024;
    unit++;
  }
  return `${new Intl.NumberFormat(lang, { maximumFractionDigits: 1 }).format(value)} ${units[unit]}`;
}

export interface OwnerFilesProps {
  /** ARN owning the files. */
  owner: string;
  purpose: string;
  accept?: string[];
  writable: boolean;
  /** Accessible name of the table. */
  label: string;
  /** Translation group of the texts. */
  texts: 'devices.library' | 'projects.files';
  nameClassName?: string;
}

/** Files of an owner ARN (files service): upload, download and deletion. */
export function OwnerFiles(props: OwnerFilesProps) {
  const { owner, purpose, accept, writable, label, texts, nameClassName } = props;
  const { t, i18n } = useTranslation();
  const client = useQueryClient();
  const confirmDelete = useConfirmDelete();
  const key = ['files', 'owner', owner];
  const list = usePagedList(key, {}, (p, signal) => listFiles(owner, p, signal), { limit: null });
  const refresh = () => client.invalidateQueries({ queryKey: key });
  const upload = useMutation({
    mutationFn: (file: File) => uploadFile(file, { owner, purpose }),
    onSuccess: (f) => {
      toast.success(t(`${texts}.uploaded`, { name: f.name }));
      void refresh();
    },
  });
  const remove = useMutation({ mutationFn: deleteFile, onSuccess: refresh });
  const open = useMutation({
    mutationFn: (id: string) => fileUrl(id, 'original'),
    onSuccess: ({ url }) => window.open(url, '_blank', 'noopener'),
  });
  const error = upload.error ?? remove.error ?? open.error;

  return (
    <>
      {writable && (
        <FileUpload
          label={t(`${texts}.upload`)}
          hint={t(`${texts}.hint`)}
          accept={accept}
          value={null}
          isDisabled={upload.isPending}
          onChange={(file) => file && upload.mutate(file)}
        />
      )}
      {upload.isPending && (
        <p role="status" className="text-sm text-tertiary">
          {t('photos.uploading')}
        </p>
      )}
      {error ? <ProblemAlert error={error} /> : null}
      <DataTable
        {...list}
        label={label}
        columns={[
          {
            id: 'name',
            header: t(`${texts}.name`),
            isRowHeader: true,
            cell: (f) => (
              <Button color="link-color" size="sm" onPress={() => open.mutate(f.id)}>
                <span className={nameClassName}>{f.name}</span>
              </Button>
            ),
          },
          {
            id: 'size',
            header: t(`${texts}.size`),
            hideBelow: 'sm',
            cell: (f) => formatSize(f.size, i18n.language),
          },
          {
            id: 'created',
            header: t(`${texts}.added`),
            hideBelow: 'md',
            cell: (f) => formatDateTime(f.created_at, i18n.language),
          },
        ]}
        getRowId={(f) => f.id}
        empty={<EmptyState compact title={t(`${texts}.empty`)} />}
        rowActions={
          writable
            ? (f) => [
                {
                  id: 'delete',
                  label: t('common.delete'),
                  destructive: true,
                  onAction: async () => {
                    if (await confirmDelete(t(`${texts}.deleteConfirm`, { name: f.name })))
                      remove.mutate(f.id);
                  },
                },
              ]
            : undefined
        }
      />
    </>
  );
}
