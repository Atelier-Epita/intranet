import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { type FormEvent, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listIssues, reportIssue, setIssueStatus } from '../../api/inventoryOps';
import type { Issue, Item } from '../../api/inventoryTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { Pagination } from '../../components/Pagination';
import { PhotoGallery } from '../../components/PhotoGallery';
import { PhotoUpload } from '../../components/PhotoUpload';
import { formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { inventoryKeys, itemArn, itemParents } from './queries';

/** Issues of an item: report (with photos) and handling (any member with the permission). */
export function IssuesTab({ item }: { item: Item }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const pager = useCursorPagination(item.id);
  const query = useQuery({
    queryKey: [...inventoryKeys.sub(item.id, 'issues'), pager.cursor],
    queryFn: ({ signal }) => listIssues({ item: item.id, cursor: pager.cursor }, signal),
    placeholderData: keepPreviousData,
  });
  return (
    <>
      {can(Permissions.issueReport) && !item.deleted_at && <ReportForm item={item} />}
      <h2>{t('inventory.issues.title')}</h2>
      <QueryState query={query}>
        {(page) =>
          page.items.length === 0 ? (
            <p className="muted">{t('inventory.issues.empty')}</p>
          ) : (
            <>
              <ul className="list-plain">
                {page.items.map((issue) => (
                  <IssueRow key={issue.id} issue={issue} handle={can(Permissions.issueHandle)} />
                ))}
              </ul>
              <Pagination {...pager.props(page.next_cursor)} />
            </>
          )
        }
      </QueryState>
    </>
  );
}

const NEXT: Record<Issue['status'], Issue['status'] | undefined> = {
  ouvert: 'en_cours',
  en_cours: 'resolu',
  resolu: undefined,
};

function IssueRow({ issue, handle }: { issue: Issue; handle: boolean }) {
  const { t, i18n } = useTranslation();
  const client = useQueryClient();
  const id = useId();
  const [resolution, setResolution] = useState('');
  const next = NEXT[issue.status];
  const mutation = useMutation({
    mutationFn: (status: Issue['status']) => setIssueStatus(issue.id, status, resolution),
    onSuccess: () =>
      client.invalidateQueries({ queryKey: inventoryKeys.sub(issue.item_id, 'issues') }),
  });
  return (
    <li>
      <div>
        <strong>{issue.title}</strong>{' '}
        <span className={issue.status === 'resolu' ? 'badge' : 'badge badge-danger'}>
          {t(`inventory.issues.statuses.${issue.status}`)}
        </span>
        <p className="muted hint">{formatDateTime(issue.created_at, i18n.language)}</p>
        {issue.description && <p>{issue.description}</p>}
        {issue.resolution && (
          <p>
            <strong>{t('inventory.issues.resolution')} :</strong> {issue.resolution}
          </p>
        )}
        {(issue.photos?.length ?? 0) > 0 && (
          <PhotoGallery fileIds={issue.photos ?? []} alt={t('inventory.issues.photoAlt')} />
        )}
      </div>
      {handle && next && (
        <div className="actions">
          {next === 'resolu' && (
            <>
              <label htmlFor={`${id}-res`} className="visually-hidden">
                {t('inventory.issues.resolution')}
              </label>
              <input
                id={`${id}-res`}
                className="input"
                placeholder={t('inventory.issues.resolution')}
                maxLength={4000}
                value={resolution}
                onChange={(e) => setResolution(e.target.value)}
              />
            </>
          )}
          <button
            type="button"
            className="button"
            disabled={mutation.isPending}
            onClick={() => mutation.mutate(next)}
          >
            {t(`inventory.issues.to.${next}`)}
          </button>
        </div>
      )}
      {mutation.isError && <ProblemAlert error={mutation.error} />}
    </li>
  );
}

function ReportForm({ item }: { item: Item }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const id = useId();
  const [title, setTitle] = useState('');
  const [description, setDescription] = useState('');
  const [photos, setPhotos] = useState<string[]>([]);
  const mutation = useMutation({
    mutationFn: () =>
      reportIssue({
        item_id: item.id,
        title: title.trim(),
        description: description || undefined,
        photos,
      }),
    onSuccess: () => {
      setTitle('');
      setDescription('');
      setPhotos([]);
      return client.invalidateQueries({ queryKey: inventoryKeys.sub(item.id, 'issues') });
    },
  });
  function onSubmit(e: FormEvent) {
    e.preventDefault();
    if (title.trim()) mutation.mutate();
  }
  return (
    <details className="filters-more">
      <summary>{t('inventory.issues.report')}</summary>
      <form onSubmit={onSubmit} aria-label={t('inventory.issues.report')}>
        <div className="field">
          <label htmlFor={`${id}-title`}>{t('inventory.issues.issueTitle')}</label>
          <input
            id={`${id}-title`}
            className="input"
            required
            maxLength={200}
            value={title}
            onChange={(e) => setTitle(e.target.value)}
          />
        </div>
        <div className="field">
          <label htmlFor={`${id}-desc`}>{t('inventory.fields.description')}</label>
          <textarea
            id={`${id}-desc`}
            className="input"
            maxLength={4000}
            value={description}
            onChange={(e) => setDescription(e.target.value)}
          />
        </div>
        <PhotoGallery
          fileIds={photos}
          alt={t('inventory.issues.photoAlt')}
          onRemove={(f) => setPhotos(photos.filter((p) => p !== f))}
        />
        <PhotoUpload
          label={t('inventory.issues.addPhoto')}
          owner={itemArn(item)}
          parents={itemParents(item)}
          purpose="issue"
          disabled={photos.length >= 20}
          onUploaded={(file) => setPhotos((list) => [...list, file.id])}
        />
        <button type="submit" className="button button-primary" disabled={mutation.isPending}>
          {t('inventory.issues.submit')}
        </button>
        {mutation.isError && <ProblemAlert error={mutation.error} />}
      </form>
    </details>
  );
}
