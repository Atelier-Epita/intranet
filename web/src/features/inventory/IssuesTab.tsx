import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { AlertTriangle } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listIssues, setIssueStatus } from '../../api/inventoryOps';
import type { Issue, IssueStatus, Item } from '../../api/inventoryTypes';
import { useProblemMessage } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { EmptyState } from '../../components/EmptyState';
import { Pagination } from '../../components/Pagination';
import { PhotoGallery } from '../../components/PhotoGallery';
import { StatusBadge, type StatusTone } from '../../components/StatusBadge';
import { toast } from '../../components/toast';
import { formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { usePagedList } from '../../lib/usePagedList';
import { IssueReportModal } from './IssueReportModal';
import { NotesModal } from './NotesModal';
import { inventoryKeys } from './queries';

const NEXT: Record<IssueStatus, IssueStatus | undefined> = {
  open: 'in_progress',
  in_progress: 'resolved',
  resolved: undefined,
};

const TONES: Record<IssueStatus, StatusTone> = {
  open: 'error',
  in_progress: 'warning',
  resolved: 'success',
};

/** Issues of an item: report (with photos) and handling (members with the permission). */
export function IssuesTab({ item }: { item: Item }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const [reporting, setReporting] = useState(false);
  const { query, pagination } = usePagedList(
    inventoryKeys.sub(item.id, 'issues'),
    { item: item.id },
    listIssues,
    { limit: null },
  );
  return (
    <div className="flex flex-col gap-4">
      {can(Permissions.issueReport) && !item.deleted_at && (
        <Button
          size="sm"
          iconLeading={AlertTriangle}
          className="self-end"
          onPress={() => setReporting(true)}
        >
          {t('inventory.issues.report')}
        </Button>
      )}
      <QueryState query={query}>
        {(page) =>
          page.items.length === 0 ? (
            <EmptyState compact title={t('inventory.issues.empty')} />
          ) : (
            <>
              <ul className="flex flex-col gap-3" aria-label={t('inventory.issues.title')}>
                {page.items.map((issue) => (
                  <IssueCard key={issue.id} issue={issue} handle={can(Permissions.issueHandle)} />
                ))}
              </ul>
              <Pagination {...pagination} />
            </>
          )
        }
      </QueryState>
      {reporting && <IssueReportModal item={item} onClose={() => setReporting(false)} />}
    </div>
  );
}

function IssueCard({ issue, handle }: { issue: Issue; handle: boolean }) {
  const { t, i18n } = useTranslation();
  const client = useQueryClient();
  const problem = useProblemMessage();
  const [resolving, setResolving] = useState(false);
  const next = NEXT[issue.status];
  const queryKey = inventoryKeys.sub(issue.item_id, 'issues');
  const start = useMutation({
    mutationFn: () => setIssueStatus(issue.id, 'in_progress'),
    onSuccess: () => client.invalidateQueries({ queryKey }),
    onError: (err) => toast.error(problem(err)),
  });
  return (
    <li className="bg-primary ring-secondary flex flex-col gap-2 rounded-xl p-4 shadow-xs ring-1">
      <div className="flex flex-wrap items-start justify-between gap-2">
        <div className="min-w-0">
          <p className="text-primary font-semibold">{issue.title}</p>
          <p className="text-tertiary text-xs">{formatDateTime(issue.created_at, i18n.language)}</p>
        </div>
        <StatusBadge tone={TONES[issue.status]}>
          {t(`inventory.issues.statuses.${issue.status}`)}
        </StatusBadge>
      </div>
      {issue.description && <p className="text-sm whitespace-pre-line">{issue.description}</p>}
      {issue.resolution && (
        <p className="text-sm">
          <strong>{t('inventory.issues.resolution')} :</strong> {issue.resolution}
        </p>
      )}
      {(issue.photos?.length ?? 0) > 0 && (
        <PhotoGallery fileIds={issue.photos ?? []} alt={t('inventory.issues.photoAlt')} />
      )}
      {handle && next && (
        <Button
          size="sm"
          color="secondary"
          className="self-start"
          isLoading={start.isPending}
          onPress={() => (next === 'resolved' ? setResolving(true) : start.mutate())}
        >
          {t(`inventory.issues.to.${next}`)}
        </Button>
      )}
      {resolving && (
        <NotesModal
          title={t('inventory.issues.to.resolved')}
          description={issue.title}
          label={t('inventory.issues.resolution')}
          save={(resolution) => setIssueStatus(issue.id, 'resolved', resolution)}
          invalidate={queryKey}
          success={t('inventory.issues.resolved')}
          onClose={() => setResolving(false)}
        />
      )}
    </li>
  );
}
