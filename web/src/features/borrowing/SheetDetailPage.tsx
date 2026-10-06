import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import { approveSheet, cancelSheet, getSheet } from '../../api/borrowing';
import type { Sheet } from '../../api/borrowingTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { ConfirmAction } from '../../components/ConfirmAction';
import { formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { DraftSection } from './DraftSection';
import { borrowingKeys, statusClass } from './queries';
import { ReturnSection } from './ReturnSection';
import { SheetTimeline } from './SheetTimeline';

export interface SheetDetailPageProps {
  sheetId: string;
  /** Item added by a label scanned through /q/<code> (drafts and returns). */
  added?: string;
  onAdded?: () => void;
}

/** Borrowing sheet: lines, then the step of its status (draft, approval, return) and timeline. */
export function SheetDetailPage({ sheetId, added, onAdded }: SheetDetailPageProps) {
  const { t } = useTranslation();
  const query = useQuery({
    queryKey: borrowingKeys.sheet(sheetId),
    queryFn: ({ signal }) => getSheet(sheetId, signal),
  });
  return (
    <section aria-labelledby="sheet-title">
      <p>
        <Link to="/app/emprunts">{t('borrowing.backToList')}</Link>
      </p>
      <QueryState query={query} lines={8}>
        {(sheet) => (
          <>
            <SheetHeader sheet={sheet} />
            {sheet.status === 'brouillon' && (
              <DraftSection sheet={sheet} added={added} onAdded={onAdded} />
            )}
            {sheet.status === 'en_attente_validation' && <ApprovalSection sheet={sheet} />}
            {(sheet.status === 'en_cours' || sheet.status === 'partiellement_rendu') && (
              <ReturnSection sheet={sheet} added={added} onAdded={onAdded} />
            )}
            <SheetTimeline sheet={sheet} />
          </>
        )}
      </QueryState>
    </section>
  );
}

function SheetHeader({ sheet }: { sheet: Sheet }) {
  const { t, i18n } = useTranslation();
  const lang = i18n.language;
  return (
    <>
      <div className="page-header">
        <h1 id="sheet-title">
          {t('borrowing.sheet.title', { name: sheet.borrower.display_name })}
        </h1>
        <span className={statusClass(sheet)}>
          {sheet.overdue ? t('borrowing.overdue') : t(`borrowing.statuses.${sheet.status}`)}
        </span>
      </div>
      <dl className="dl">
        <div className="dl-row">
          <dt>{t('borrowing.fields.borrower')}</dt>
          <dd>
            {sheet.borrower.kind === 'external' &&
            sheet.borrower.person_id &&
            !sheet.borrower.erased ? (
              <Link
                to="/app/emprunts/personnes/$personId"
                params={{ personId: sheet.borrower.person_id }}
              >
                {sheet.borrower.display_name}
              </Link>
            ) : (
              sheet.borrower.display_name
            )}{' '}
            <span className="muted">({t(`borrowing.kinds.${sheet.borrower.kind}`)})</span>
          </dd>
        </div>
        <div className="dl-row">
          <dt>{t('borrowing.fields.due')}</dt>
          <dd>{formatDateTime(sheet.due_at, lang)}</dd>
        </div>
        <div className="dl-row">
          <dt>{t('inventory.fields.site')}</dt>
          <dd>{sheet.site_id}</dd>
        </div>
        {sheet.purpose && (
          <div className="dl-row">
            <dt>{t('borrowing.fields.purpose')}</dt>
            <dd>{sheet.purpose}</dd>
          </div>
        )}
        {sheet.project_id && (
          <div className="dl-row">
            <dt>{t('borrowing.fields.project')}</dt>
            <dd>{sheet.project_id}</dd>
          </div>
        )}
      </dl>
      <h2>{t('borrowing.sheet.lines', { count: sheet.lines.length })}</h2>
      <ul className="list-plain">
        {sheet.lines.map((line) => (
          <li key={line.item_id}>
            <Link to="/app/inventaire/$itemId" params={{ itemId: line.item_id }}>
              {line.name}
            </Link>
            <span>
              {line.short_code && <code className="muted">{line.short_code}</code>}{' '}
              {line.returned_at && (
                <span className="badge">
                  {t('borrowing.sheet.returnedAt', {
                    date: formatDateTime(line.returned_at, lang),
                  })}
                </span>
              )}
            </span>
          </li>
        ))}
      </ul>
    </>
  );
}

/** Approval by a member with the permission (a member borrower may approve their own sheet). */
function ApprovalSection({ sheet }: { sheet: Sheet }) {
  const { t } = useTranslation();
  const { me, can } = useSession();
  const client = useQueryClient();
  const save = (next: Sheet) => {
    client.setQueryData(borrowingKeys.sheet(sheet.id), next);
    void client.invalidateQueries({ queryKey: borrowingKeys.lists() });
  };
  const approve = useMutation({ mutationFn: () => approveSheet(sheet.id), onSuccess: save });
  const cancel = useMutation({ mutationFn: () => cancelSheet(sheet.id), onSuccess: save });
  const self = sheet.borrower.kind === 'member' && sheet.borrower.member_id === me.id;
  const canApprove = can(Permissions.borrowingApprove);
  return (
    <section className="section" aria-labelledby="sheet-approval">
      <h2 id="sheet-approval">{t('borrowing.approval.title')}</h2>
      <p>{t('borrowing.approval.lead')}</p>
      <div className="actions">
        {canApprove && (
          <button
            type="button"
            className="button button-primary"
            disabled={approve.isPending}
            onClick={() => approve.mutate()}
          >
            {self ? t('borrowing.approval.approveSelf') : t('borrowing.approval.approve')}
          </button>
        )}
        <ConfirmAction
          danger
          label={t('borrowing.cancel')}
          message={t('borrowing.cancelConfirm')}
          onConfirm={() => cancel.mutateAsync()}
        />
      </div>
      {!canApprove && <p className="muted">{t('borrowing.approval.waiting')}</p>}
      {approve.isError && <ProblemAlert error={approve.error} />}
      {cancel.isError && <ProblemAlert error={cancel.error} />}
    </section>
  );
}
