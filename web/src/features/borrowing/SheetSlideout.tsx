import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { Button } from '@ui/base/buttons/button';
import { CheckCircle } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { approveSheet, cancelSheet } from '../../api/borrowing';
import type { Sheet } from '../../api/borrowingTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { DetailList } from '../../components/DetailList';
import { useConfirm } from '../../components/overlay/ConfirmDialog';
import { RouteSlideout } from '../../components/overlay/RouteModal';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { toast } from '../../components/toast';
import { formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { useSearchParam } from '../../lib/useSearchParam';
import { ResourceLink } from '../hovercard/HoverCard';
import { DraftSection } from './DraftSection';
import { PanelSection } from './PanelSection';
import { BorrowingOverlays, borrowingKeys, useSheet } from './queries';
import { ReturnSection } from './ReturnSection';
import { SheetStatusBadge } from './SheetStatusBadge';
import { SheetTimeline } from './SheetTimeline';
import { SigningSection, useSigningOutcome } from './SigningSection';

const LINK = 'font-medium text-brand-secondary underline-offset-2 hover:underline';

function useSheetPanel() {
  return useRouteOverlay(BorrowingOverlays.sheet, { param: 'panel', keys: ['add'] });
}

function PanelTitle() {
  const { t } = useTranslation();
  const sheet = useSheet(useSheetPanel().id).data;
  return (
    <>
      {sheet
        ? t('borrowing.sheet.title', { name: sheet.borrower.display_name })
        : t('borrowing.sheet.loading')}
    </>
  );
}

function PanelMeta() {
  const sheet = useSheet(useSheetPanel().id).data;
  return sheet ? <SheetStatusBadge sheet={sheet} /> : null;
}

/** Sheet slide-out (`?panel=sheet&id=…`): summary, lines, the step of its status, history. */
export function SheetSlideout() {
  return (
    <RouteSlideout
      name={BorrowingOverlays.sheet}
      keys={['add']}
      size="lg"
      title={<PanelTitle />}
      description={<PanelMeta />}
    >
      {({ id }) => (id ? <SheetPanel id={id} /> : null)}
    </RouteSlideout>
  );
}

function SheetPanel({ id }: { id: string }) {
  const query = useSheet(id);
  return (
    <QueryState query={query} lines={8}>
      {(sheet) => <SheetBody sheet={sheet} />}
    </QueryState>
  );
}

function SheetBody({ sheet }: { sheet: Sheet }) {
  const { t, i18n } = useTranslation();
  const lang = i18n.language;
  const [added, setAdded] = useSearchParam('add');
  const onAdded = () => setAdded(undefined);
  const onWithdraw = useSigningOutcome(sheet);
  const { borrower } = sheet;
  const person =
    borrower.kind === 'external' && borrower.person_id && !borrower.erased
      ? borrower.person_id
      : null;
  return (
    <div className="flex flex-col gap-5">
      <DetailList
        rows={[
          [
            t('borrowing.fields.borrower'),
            <span key="b">
              {person ? (
                <Link
                  to="/app/borrowing/people"
                  search={{ panel: BorrowingOverlays.person, id: person }}
                  className={LINK}
                >
                  {borrower.display_name}
                </Link>
              ) : (
                borrower.display_name
              )}{' '}
              <span className="font-normal text-tertiary">
                ({t(`borrowing.kinds.${borrower.kind}`)})
              </span>
            </span>,
          ],
          [t('borrowing.fields.due'), formatDateTime(sheet.due_at, lang)],
          [t('inventory.fields.site'), sheet.site_id],
          [t('borrowing.fields.purpose'), sheet.purpose],
          [
            t('borrowing.fields.project'),
            sheet.project_id ? (
              <ResourceLink key="project" kind="project" id={sheet.project_id} />
            ) : undefined,
          ],
        ]}
      />
      <PanelSection title={t('borrowing.sheet.lines', { count: sheet.lines.length })}>
        <ul className="divide-y divide-secondary overflow-hidden rounded-xl ring-1 ring-secondary">
          {sheet.lines.map((line) => (
            <li
              key={line.item_id}
              className="flex flex-wrap items-center gap-x-3 gap-y-1 px-3 py-2.5 text-sm"
            >
              <ResourceLink
                kind="item"
                id={line.item_id}
                className={`${LINK} min-w-0 flex-1 truncate`}
              >
                {line.name}
              </ResourceLink>
              {line.short_code && <code className="text-tertiary text-xs">{line.short_code}</code>}
              {line.returned_at && (
                <span className="w-full text-success-primary text-xs sm:w-auto">
                  {t('borrowing.sheet.returnedAt', {
                    date: formatDateTime(line.returned_at, lang),
                  })}
                </span>
              )}
            </li>
          ))}
        </ul>
      </PanelSection>
      {sheet.status === 'draft' && <DraftSection sheet={sheet} added={added} onAdded={onAdded} />}
      {sheet.status === 'awaiting_signature' && (
        <SigningSection sheet={sheet} onWithdraw={onWithdraw} />
      )}
      {sheet.status === 'pending_approval' && <ApprovalSection sheet={sheet} />}
      {(sheet.status === 'checked_out' || sheet.status === 'partially_returned') && (
        <ReturnSection sheet={sheet} added={added} onAdded={onAdded} />
      )}
      <PanelSection title={t('borrowing.timeline.title')}>
        <SheetTimeline sheet={sheet} />
      </PanelSection>
    </div>
  );
}

/** Approval by a member with the permission (a member borrower may approve their own sheet). */
function ApprovalSection({ sheet }: { sheet: Sheet }) {
  const { t } = useTranslation();
  const { me, can } = useSession();
  const confirm = useConfirm();
  const client = useQueryClient();
  const save = (next: Sheet) => {
    client.setQueryData(borrowingKeys.sheet(sheet.id), next);
    void client.invalidateQueries({ queryKey: borrowingKeys.lists() });
  };
  const approve = useMutation({
    mutationFn: () => approveSheet(sheet.id),
    onSuccess: (next) => {
      save(next);
      toast.success(t('borrowing.approval.done'));
    },
  });
  const cancel = useMutation({ mutationFn: () => cancelSheet(sheet.id), onSuccess: save });
  const self = sheet.borrower.kind === 'member' && sheet.borrower.member_id === me.id;
  const canApprove = can(Permissions.borrowingApprove);
  return (
    <PanelSection title={t('borrowing.approval.title')}>
      <p className="text-sm">{t('borrowing.approval.lead')}</p>
      <div className="flex flex-wrap gap-2">
        {canApprove && (
          <Button
            size="md"
            iconLeading={CheckCircle}
            isLoading={approve.isPending}
            onPress={() => approve.mutate()}
          >
            {self ? t('borrowing.approval.approveSelf') : t('borrowing.approval.approve')}
          </Button>
        )}
        <Button
          size="md"
          color="secondary-destructive"
          onPress={async () => {
            const ok = await confirm({
              title: t('borrowing.cancel'),
              description: t('borrowing.cancelConfirm'),
              confirmLabel: t('borrowing.cancel'),
              destructive: true,
            });
            if (ok) cancel.mutate();
          }}
        >
          {t('borrowing.cancel')}
        </Button>
      </div>
      {!canApprove && <p className="text-sm text-tertiary">{t('borrowing.approval.waiting')}</p>}
      {approve.isError && <ProblemAlert error={approve.error} />}
      {cancel.isError && <ProblemAlert error={cancel.error} />}
    </PanelSection>
  );
}
