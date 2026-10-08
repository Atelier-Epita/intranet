import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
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
import { FormModal } from '../../components/form/FormModal';
import { TextAreaField } from '../../components/form/fields';
import { Pagination } from '../../components/Pagination';
import { PhotoGallery } from '../../components/PhotoGallery';
import { StatusBadge, type StatusTone } from '../../components/StatusBadge';
import { toast } from '../../components/toast';
import { formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { IssueReportModal } from './IssueReportModal';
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
  const pager = useCursorPagination(item.id);
  const query = useQuery({
    queryKey: [...inventoryKeys.sub(item.id, 'issues'), pager.cursor],
    queryFn: ({ signal }) => listIssues({ item: item.id, cursor: pager.cursor }, signal),
    placeholderData: keepPreviousData,
  });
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
              <Pagination {...pager.props(page.next_cursor)} />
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
  const refresh = () =>
    client.invalidateQueries({ queryKey: inventoryKeys.sub(issue.item_id, 'issues') });
  const start = useMutation({
    mutationFn: () => setIssueStatus(issue.id, 'in_progress'),
    onSuccess: refresh,
    onError: (err) => toast.error(problem(err)),
  });
  return (
    <li className="flex flex-col gap-2 rounded-xl bg-primary p-4 shadow-xs ring-1 ring-secondary">
      <div className="flex flex-wrap items-start justify-between gap-2">
        <div className="min-w-0">
          <p className="font-semibold text-primary">{issue.title}</p>
          <p className="text-tertiary text-xs">{formatDateTime(issue.created_at, i18n.language)}</p>
        </div>
        <StatusBadge tone={TONES[issue.status]}>
          {t(`inventory.issues.statuses.${issue.status}`)}
        </StatusBadge>
      </div>
      {issue.description && <p className="whitespace-pre-line text-sm">{issue.description}</p>}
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
        <ResolveModal issue={issue} onDone={refresh} onClose={() => setResolving(false)} />
      )}
    </li>
  );
}

function ResolveModal(props: { issue: Issue; onDone: () => unknown; onClose: () => void }) {
  const { t } = useTranslation();
  const [resolution, setResolution] = useState('');
  const mutation = useMutation({
    mutationFn: () => setIssueStatus(props.issue.id, 'resolved', resolution.trim()),
    onSuccess: () => {
      toast.success(t('inventory.issues.resolved'));
      props.onClose();
      return props.onDone();
    },
  });
  return (
    <FormModal
      isOpen
      onOpenChange={(open) => !open && props.onClose()}
      title={t('inventory.issues.to.resolved')}
      description={props.issue.title}
      onSubmit={() => mutation.mutate()}
      isSubmitting={mutation.isPending}
      error={mutation.error}
      submitLabel={t('inventory.issues.to.resolved')}
      size="sm"
    >
      <TextAreaField
        label={t('inventory.issues.resolution')}
        maxLength={4000}
        rows={4}
        value={resolution}
        onChange={setResolution}
      />
    </FormModal>
  );
}
