import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { deviceArn } from '../../api/devices';
import type { Device } from '../../api/deviceTypes';
import { deleteFile, fileUrl, listFiles, uploadFile } from '../../api/files';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { ConfirmAction } from '../../components/ConfirmAction';
import { Pagination } from '../../components/Pagination';
import { formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { formatSize } from '../projects/FilesTab';
import { ProjectPicker } from '../projects/ProjectPicker';

export const DESIGN = 'design';

/** Files of an owner ARN with upload (purpose `design`), download and deletion. */
export function OwnerFiles({
  owner,
  writable,
  title,
}: {
  owner: string;
  writable: boolean;
  title: string;
}) {
  const { t, i18n } = useTranslation();
  const id = useId();
  const client = useQueryClient();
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
    onSuccess: refresh,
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
    <section aria-label={title}>
      <h4>{title}</h4>
      {writable && (
        <div className="field">
          <label htmlFor={`${id}-upload`}>{t('devices.library.upload')}</label>
          <input
            id={`${id}-upload`}
            type="file"
            className="input"
            accept=".svg,.pdf,.dst,.exp,.pes,.jef,.png,.jpg,.jpeg,.webp"
            disabled={upload.isPending}
            onChange={(e) => {
              const file = e.target.files?.[0];
              if (file) upload.mutate(file);
              e.target.value = '';
            }}
          />
          <span className="muted hint">{t('devices.library.hint')}</span>
        </div>
      )}
      {upload.isPending && <p role="status">{t('photos.uploading')}</p>}
      {error ? <ProblemAlert error={error} /> : null}
      <QueryState query={query}>
        {(page) =>
          page.items.length === 0 ? (
            <p className="muted">{t('devices.library.empty')}</p>
          ) : (
            <>
              <ul className="list-plain">
                {page.items.map((f) => (
                  <li key={f.id}>
                    <span>
                      <button
                        type="button"
                        className="button-reset link"
                        onClick={() => open(f.id)}
                      >
                        {f.name}
                      </button>{' '}
                      <span className="muted hint">
                        {formatSize(f.size, i18n.language)} ·{' '}
                        {formatDateTime(f.created_at, i18n.language)}
                      </span>
                    </span>
                    {writable && (
                      <ConfirmAction
                        danger
                        label={t('common.delete')}
                        message={t('devices.library.deleteConfirm', { name: f.name })}
                        onConfirm={() => remove.mutateAsync(f.id)}
                      />
                    )}
                  </li>
                ))}
              </ul>
              <Pagination {...pager.props(page.next_cursor)} />
            </>
          )
        }
      </QueryState>
    </section>
  );
}

/** Design library of a cutter or embroidery machine, plus the designs of a chosen project. */
export function FileLibrary({ device }: { device: Device }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const id = useId();
  const [projectId, setProjectId] = useState('');
  const writable = can(Permissions.deviceFileManage) || can(Permissions.devicesUpdate);
  return (
    <section aria-labelledby="library-title">
      <h3 id="library-title">{t('devices.library.title')}</h3>
      <OwnerFiles
        owner={deviceArn(device)}
        writable={writable}
        title={t('devices.library.device')}
      />
      <div className="field">
        <label htmlFor={`${id}-project`}>{t('devices.library.project')}</label>
        <ProjectPicker
          id={`${id}-project`}
          value={projectId}
          site={device.site_id}
          onChange={(p) => setProjectId(p)}
        />
      </div>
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
