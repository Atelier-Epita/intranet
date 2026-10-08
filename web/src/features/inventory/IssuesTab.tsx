import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listIssues, setIssueStatus } from '../../api/inventoryOps';
import type { Issue, Item } from '../../api/inventoryTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { Pagination } from '../../components/Pagination';
import { PhotoGallery } from '../../components/PhotoGallery';
import { formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { IssueReportForm } from './IssueReportForm';
import { inventoryKeys } from './queries';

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
      {can(Permissions.issueReport) && !item.deleted_at && <IssueReportForm item={item} />}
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
  open: 'in_progress',
  in_progress: 'resolved',
  resolved: undefined,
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
        <span className={issue.status === 'resolved' ? 'badge' : 'badge badge-danger'}>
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
          {next === 'resolved' && (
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
