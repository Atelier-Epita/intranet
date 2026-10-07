import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { deleteFile, fileUrl, listFiles, uploadFile } from '../../api/files';
import { projectArn } from '../../api/projects';
import type { Project } from '../../api/projectTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { ConfirmAction } from '../../components/ConfirmAction';
import { Pagination } from '../../components/Pagination';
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
  const id = useId();
  const client = useQueryClient();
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
    onSuccess: refresh,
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
    <section aria-labelledby="files-title">
      <h2 id="files-title">{t('projects.tabs.files')}</h2>
      {writable && (
        <div className="field">
          <label htmlFor={`${id}-upload`}>{t('projects.files.upload')}</label>
          <input
            id={`${id}-upload`}
            type="file"
            className="input"
            disabled={upload.isPending}
            onChange={(e) => {
              const file = e.target.files?.[0];
              if (file) upload.mutate(file);
              e.target.value = '';
            }}
          />
          <span className="muted hint">{t('projects.files.hint')}</span>
        </div>
      )}
      {upload.isPending && <p role="status">{t('photos.uploading')}</p>}
      {(upload.error ?? remove.error ?? openError) ? (
        <ProblemAlert error={upload.error ?? remove.error ?? openError} />
      ) : null}
      <QueryState query={query}>
        {(page) =>
          page.items.length === 0 ? (
            <p className="muted">{t('projects.files.empty')}</p>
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
                        message={t('projects.removeConfirm', { name: f.name })}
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
