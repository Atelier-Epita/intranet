import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { deleteFile, fileUrl, listFiles, uploadFile } from '../../api/files';
import { projectArn } from '../../api/projects';
import type { Project } from '../../api/projectTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { FileUpload } from '../../components/form/FileUpload';
import { useConfirm } from '../../components/overlay/ConfirmDialog';
import { toast } from '../../components/toast';
import { formatDateTime } from '../../lib/dates';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { capable } from './queries';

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

/** Files of a project (files service, owner = project ARN): list, download, upload, delete. */
export function FilesTab({ project }: { project: Project }) {
  const { t, i18n } = useTranslation();
  const client = useQueryClient();
  const confirm = useConfirm();
  const owner = projectArn(project);
  const pager = useCursorPagination(owner);
  const [openError, setOpenError] = useState<unknown>(null);
  const key = ['files', 'owner', owner];
  const query = useQuery({
    queryKey: [...key, pager.cursor],
    queryFn: ({ signal }) => listFiles(owner, { cursor: pager.cursor }, signal),
    placeholderData: keepPreviousData,
  });
  const refresh = () => client.invalidateQueries({ queryKey: key });
  const upload = useMutation({
    mutationFn: (file: File) => uploadFile(file, { owner, purpose: 'document' }),
    onSuccess: (f) => {
      toast.success(t('projects.files.uploaded', { name: f.name }));
      void refresh();
    },
  });
  const remove = useMutation({ mutationFn: deleteFile, onSuccess: refresh });
  const writable = capable(project, 'files_write');

  async function open(fileId: string) {
    setOpenError(null);
    try {
      const { url } = await fileUrl(fileId, 'original');
      window.open(url, '_blank', 'noopener');
    } catch (err) {
      setOpenError(err);
    }
  }

  return (
    <section aria-labelledby="files-title" className="flex flex-col gap-4">
      <h3 id="files-title" className="font-semibold text-md text-primary">
        {t('projects.tabs.files')}
      </h3>
      {writable && (
        <FileUpload
          label={t('projects.files.upload')}
          hint={t('projects.files.hint')}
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
      {(upload.error ?? remove.error ?? openError) ? (
        <ProblemAlert error={upload.error ?? remove.error ?? openError} />
      ) : null}
      <DataTable
        label={t('projects.tabs.files')}
        columns={[
          {
            id: 'name',
            header: t('projects.files.name'),
            isRowHeader: true,
            cell: (f) => (
              <Button color="link-color" size="sm" onPress={() => open(f.id)}>
                {f.name}
              </Button>
            ),
          },
          {
            id: 'size',
            header: t('projects.files.size'),
            hideBelow: 'sm',
            cell: (f) => formatSize(f.size, i18n.language),
          },
          {
            id: 'created',
            header: t('projects.fields.createdAt'),
            hideBelow: 'md',
            cell: (f) => formatDateTime(f.created_at, i18n.language),
          },
        ]}
        rows={query.data?.items}
        getRowId={(f) => f.id}
        isLoading={query.isPending}
        error={query.error}
        onRetry={() => query.refetch()}
        empty={<EmptyState compact title={t('projects.files.empty')} />}
        rowActions={
          writable
            ? (f) => [
                {
                  id: 'delete',
                  label: t('common.delete'),
                  destructive: true,
                  onAction: async () => {
                    const ok = await confirm({
                      title: t('projects.removeConfirm', { name: f.name }),
                      confirmLabel: t('common.delete'),
                      destructive: true,
                    });
                    if (ok) remove.mutate(f.id);
                  },
                },
              ]
            : undefined
        }
        pagination={pager.props(query.data?.next_cursor)}
      />
    </section>
  );
}
