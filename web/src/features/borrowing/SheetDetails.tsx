import { Button } from '@ui/base/buttons/button';
import { CheckCircle } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { approveSheet } from '../../api/borrowing';
import type { Sheet } from '../../api/borrowingTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { ActionBar } from '../../components/ActionBar';
import { ModalFrame } from '../../components/overlay/AppModal';
import { toast } from '../../components/toast';
import { Permissions } from '../../lib/permissions';
import { useSearchParam } from '../../lib/useSearchParam';
import { PanelSection } from './PanelSection';
import { useSheet } from './queries';
import { ReturnSection } from './ReturnSection';
import { SheetFlow } from './SheetFlow';
import { SheetStatusBadge } from './SheetStatusBadge';
import { SheetLines, SheetSummary } from './SheetSummary';
import { SheetTimeline } from './SheetTimeline';
import { useSigningOutcome } from './SigningSection';
import { useCancelSheet, useSheetAction } from './useSheetAction';

interface SheetContentProps {
  id: string;
  /** The sheet was just created: its remaining steps follow on. */
  continued?: boolean;
}

/** A sheet (`?panel=sheet&id=…`): the steps left until it is signed, then its details. */
export function SheetContent({ id, continued }: SheetContentProps) {
  const { t } = useTranslation();
  const query = useSheet(id);
  if (query.data) return <LoadedSheet sheet={query.data} continued={continued} />;
  return (
    <ModalFrame title={t('borrowing.sheet.loading')}>
      <QueryState query={query} lines={8}>
        {() => null}
      </QueryState>
    </ModalFrame>
  );
}

function LoadedSheet({ sheet, continued }: { sheet: Sheet; continued?: boolean }) {
  const { t } = useTranslation();
  const [added, setAdded] = useSearchParam('add');
  const onAdded = () => setAdded(undefined);
  const onWithdraw = useSigningOutcome(sheet);
  if (sheet.status === 'draft' || sheet.status === 'awaiting_signature') {
    return (
      <SheetFlow
        sheet={sheet}
        continued={continued}
        added={added}
        onAdded={onAdded}
        onWithdraw={onWithdraw}
      />
    );
  }
  return (
    <ModalFrame
      bodyKey="details"
      title={t('borrowing.sheet.title', { name: sheet.borrower.display_name })}
      description={<SheetStatusBadge sheet={sheet} />}
      shareable
    >
      <div className="flex flex-col gap-5">
        <SheetSummary sheet={sheet} />
        <SheetLines sheet={sheet} />
        {sheet.status === 'pending_approval' && <ApprovalSection sheet={sheet} />}
        {(sheet.status === 'checked_out' || sheet.status === 'partially_returned') && (
          <ReturnSection sheet={sheet} added={added} onAdded={onAdded} />
        )}
        <PanelSection title={t('borrowing.timeline.title')}>
          <SheetTimeline sheet={sheet} />
        </PanelSection>
      </div>
    </ModalFrame>
  );
}

/** Approval by a member with the permission (a member borrower may approve their own sheet). */
function ApprovalSection({ sheet }: { sheet: Sheet }) {
  const { t } = useTranslation();
  const { me, can } = useSession();
  const approve = useSheetAction(
    sheet,
    () => approveSheet(sheet.id),
    () => toast.success(t('borrowing.approval.done')),
  );
  const cancel = useCancelSheet(sheet);
  const self = sheet.borrower.kind === 'member' && sheet.borrower.member_id === me.id;
  const canApprove = can(Permissions.borrowingApprove);
  return (
    <PanelSection title={t('borrowing.approval.title')}>
      <p className="text-sm">{t('borrowing.approval.lead')}</p>
      <ActionBar>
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
        <Button size="md" color="secondary-destructive" onPress={cancel.ask}>
          {t('borrowing.cancel')}
        </Button>
      </ActionBar>
      {!canApprove && <p className="text-sm text-tertiary">{t('borrowing.approval.waiting')}</p>}
      {approve.isError && <ProblemAlert error={approve.error} />}
      {cancel.isError && <ProblemAlert error={cancel.error} />}
    </PanelSection>
  );
}
