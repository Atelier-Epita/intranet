import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { deviceArn } from '../../api/devices';
import type { Device } from '../../api/deviceTypes';
import { deleteFile, fileUrl, listFiles, uploadFile } from '../../api/files';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { FileUpload } from '../../components/form/FileUpload';
import { useConfirm } from '../../components/overlay/ConfirmDialog';
import { toast } from '../../components/toast';
import { formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { formatSize } from '../projects/FilesTab';
import { ProjectPicker } from '../projects/ProjectPicker';

export const DESIGN = 'design';

const ACCEPT = ['.svg', '.pdf', '.dst', '.exp', '.pes', '.jef', '.png', '.jpg', '.jpeg', '.webp'];

interface OwnerFilesProps {
  owner: string;
  writable: boolean;
  title: string;
}

/** Files of an owner ARN with upload (purpose `design`), download and deletion. */
export function OwnerFiles({ owner, writable, title }: OwnerFilesProps) {
  const { t, i18n } = useTranslation();
  const client = useQueryClient();
  const confirm = useConfirm();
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
    mutationFn: (file: File) => uploadFile(file, { owner, purpose: DESIGN }),
    onSuccess: (f) => {
      toast.success(t('devices.library.uploaded', { name: f.name }));
      void refresh();
    },
  });
  const remove = useMutation({ mutationFn: deleteFile, onSuccess: refresh });

  async function open(fileId: string) {
    setOpenError(null);
    try {
      const { url } = await fileUrl(fileId, 'original');
      window.open(url, '_blank', 'noopener');
    } catch (err) {
      setOpenError(err);
    }
  }

  const error = upload.error ?? remove.error ?? openError;
  return (
    <section aria-label={title} className="flex flex-col gap-3">
      <h4 className="font-semibold text-primary text-sm">{title}</h4>
      {writable && (
        <FileUpload
          label={t('devices.library.upload')}
          hint={t('devices.library.hint')}
          accept={ACCEPT}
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
        label={title}
        columns={[
          {
            id: 'name',
            header: t('devices.library.name'),
            isRowHeader: true,
            cell: (f) => (
              <Button color="link-color" size="sm" onPress={() => open(f.id)}>
                <span className="block max-w-44 truncate sm:max-w-72">{f.name}</span>
              </Button>
            ),
          },
          {
            id: 'size',
            header: t('devices.library.size'),
            hideBelow: 'sm',
            cell: (f) => formatSize(f.size, i18n.language),
          },
          {
            id: 'created',
            header: t('devices.library.added'),
            hideBelow: 'md',
            cell: (f) => formatDateTime(f.created_at, i18n.language),
          },
        ]}
        rows={query.data?.items}
        getRowId={(f) => f.id}
        isLoading={query.isPending}
        error={query.error}
        onRetry={() => query.refetch()}
        empty={<EmptyState compact title={t('devices.library.empty')} />}
        rowActions={
          writable
            ? (f) => [
                {
                  id: 'delete',
                  label: t('common.delete'),
                  destructive: true,
                  onAction: async () => {
                    const ok = await confirm({
                      title: t('devices.library.deleteConfirm', { name: f.name }),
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

/** Design library of a cutter or embroidery machine, plus the designs of a chosen project. */
export function LibraryTab({ device }: { device: Device }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const [projectId, setProjectId] = useState('');
  const writable = can(Permissions.deviceFileManage) || can(Permissions.devicesUpdate);
  return (
    <section aria-labelledby="library-title" className="flex flex-col gap-6">
      <h3 id="library-title" className="font-semibold text-md text-primary">
        {t('devices.library.title')}
      </h3>
      <OwnerFiles
        owner={deviceArn(device)}
        writable={writable}
        title={t('devices.library.device')}
      />
      <ProjectPicker
        label={t('devices.library.project')}
        value={projectId}
        site={device.site_id}
        onChange={(p) => setProjectId(p)}
      />
      {projectId && (
        <OwnerFiles
          key={projectId}
          owner={`atl:projects:${device.site_id}:project/${projectId}`}
          writable
          title={t('devices.library.projectFiles')}
        />
      )}
    </section>
  );
}
