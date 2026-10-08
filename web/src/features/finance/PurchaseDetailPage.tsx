import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { getPurchase, updatePurchase } from '../../api/financeOps';
import type { Purchase, PurchaseInput, PurchaseStatus } from '../../api/financeOpsTypes';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { formatDate, formatDateTime } from '../../lib/dates';
import { serverFieldErrors } from '../../lib/forms';
import { Permissions } from '../../lib/permissions';
import { MemberName } from '../projects/MemberName';
import { capable } from './access';
import { StatusBadge } from './common';
import { DocHeader } from './DocHeader';
import styles from './Finance.module.css';
import { LinesTable } from './LinesTable';
import { PurchaseActions } from './PurchaseActions';
import { PurchaseForm, purchaseValues } from './PurchaseForm';
import { financeKeys } from './queries';
import { TotalsView } from './TotalsView';

const STEPS: PurchaseStatus[] = [
  'requested',
  'approved',
  'ordered',
  'partially_received',
  'received',
  'invoiced',
  'paid',
];

/** Steps of the purchase workflow with their dates (refused / cancelled end the flow). */
export function purchaseTimeline(p: Purchase): { status: PurchaseStatus; at?: string }[] {
  const dates: Partial<Record<PurchaseStatus, string | undefined>> = {
    requested: p.created_at,
    approved: p.approved_at,
    ordered: p.ordered_at,
    received: p.received_at,
    invoiced: p.supplier_invoice_date,
  };
  const partial = p.status === 'partially_received' || (p.receipts?.length ?? 0) > 1;
  const steps = STEPS.filter((s) => s !== 'partially_received' || partial).map((status) => ({
    status,
    at: status === 'partially_received' ? p.receipts?.[0]?.received_at : dates[status],
  }));
  if (p.status === 'rejected') {
    return [
      { status: 'requested', at: p.created_at },
      { status: 'rejected', at: p.approved_at },
    ];
  }
  if (p.status === 'cancelled') return [...steps.filter((s) => s.at), { status: 'cancelled' }];
  return steps;
}

/** Purchase: workflow timeline, lines, totals and the actions allowed to the caller. */
export function PurchaseDetailPage({ id }: { id: string }) {
  const { t } = useTranslation();
  const query = useQuery({
    queryKey: financeKeys.detail('purchases', id),
    queryFn: ({ signal }) => getPurchase(id, signal),
  });
  return (
    <section aria-labelledby="purchase-title">
      <p>
        <Link to="/app/finance/purchases">{t('finance.backToList')}</Link>
      </p>
      <QueryState query={query} lines={8}>
        {(p) => <PurchaseView key={p.version} purchase={p} />}
      </QueryState>
    </section>
  );
}

function PurchaseView({ purchase }: { purchase: Purchase }) {
  const { t, i18n } = useTranslation();
  const { me, can } = useSession();
  const client = useQueryClient();
  const [editing, setEditing] = useState(false);
  const [initial] = useState(() => purchaseValues(purchase, i18n.language));
  const save = useMutation({
    mutationFn: (input: PurchaseInput) => updatePurchase(purchase.id, input),
    onSuccess: (p) => {
      client.setQueryData(financeKeys.detail('purchases', p.id), p);
      void client.invalidateQueries({ queryKey: financeKeys.list('purchases') });
    },
  });
  const requester = purchase.requested_by === me.id;
  const editable = capable(
    purchase,
    'edit',
    purchase.status === 'requested' && (requester || can(Permissions.purchaseApprove)),
  );
  const lang = i18n.language;
  const steps = purchaseTimeline(purchase);
  return (
    <>
      <div className="page-header">
        <h2 id="purchase-title">{purchase.title}</h2>
        <StatusBadge kind="purchase" status={purchase.status} />
      </div>
      <DocHeader doc={purchase} />
      <p className="muted">
        {t('finance.purchases.requestedBy')} <MemberName id={purchase.requested_by} />
        {purchase.approved_by && (
          <>
            {' · '}
            {t('finance.purchases.decidedBy')} <MemberName id={purchase.approved_by} />
          </>
        )}
      </p>
      {purchase.decision_comment && (
        <p>
          {t('finance.comment')} : {purchase.decision_comment}
        </p>
      )}
      <h3>{t('finance.purchases.timeline')}</h3>
      <ol className={styles.timeline}>
        {steps.map((s) => (
          <li key={s.status} aria-current={s.status === purchase.status ? 'step' : undefined}>
            {t(`finance.statuses.purchase.${s.status}`)}
            {s.at && (
              <span className="muted">
                {' '}
                — {s.at.length > 10 ? formatDateTime(s.at, lang) : formatDate(s.at, lang)}
              </span>
            )}
          </li>
        ))}
      </ol>
      {purchase.justification && <p>{purchase.justification}</p>}
      <PurchaseActions purchase={purchase} requester={requester} />
      {editable && !editing && (
        <button type="button" className="button" onClick={() => setEditing(true)}>
          {t('common.edit')}
        </button>
      )}
      {editing ? (
        <PurchaseForm
          initial={initial}
          siteLocked
          serverErrors={serverFieldErrors(save.error)}
          pending={save.isPending}
          error={save.error}
          onSubmit={(input) => save.mutate({ ...input, site_id: purchase.site_id })}
        />
      ) : (
        <LinesTable lines={purchase.lines} />
      )}
      <TotalsView totals={purchase.totals} title={t('finance.totals.saved')} />
    </>
  );
}
