import { useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { CheckCircle, Edit01, Send01, Trash01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { deleteExpense, getExpense, moveExpense } from '../../api/financeOps';
import type { Expense } from '../../api/financeOpsTypes';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { AppSlideout } from '../../components/overlay/AppSlideout';
import { formatDate } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { MemberName } from '../projects/MemberName';
import { capable, paymentAccess } from './access';
import { DecisionModal } from './DecisionModal';
import { useActionModal, useEditorModal, useFinancePanel } from './overlays';
import { PaymentFormModal } from './PaymentFormModal';
import { financeKeys } from './queries';
import {
  ActionRow,
  Callout,
  DetailList,
  FileButton,
  FinanceStatus,
  Money,
  PanelSection,
  useSiteName,
} from './ui';
import { useActionDialog } from './useActionDialog';

/** Expense claim slide-out (`?panel=expense&id=…`). */
export function ExpensePanel() {
  const { t } = useTranslation();
  const panel = useFinancePanel('expense');
  const id = panel.id ?? '';
  const query = useQuery({
    queryKey: financeKeys.detail('expenses', id),
    queryFn: ({ signal }) => getExpense(id, signal),
    enabled: panel.isOpen && id !== '',
  });
  const e = query.data;
  return (
    <AppSlideout
      isOpen={panel.isOpen && id !== ''}
      onOpenChange={panel.onOpenChange}
      size="md"
      title={e?.title ?? t('finance.sections.expenses')}
      description={e && <FinanceStatus kind="expense" status={e.status} />}
    >
      <QueryState query={query} lines={6}>
        {(expense) => <ExpenseDetails expense={expense} onDeleted={panel.close} />}
      </QueryState>
    </AppSlideout>
  );
}

function ExpenseDetails({ expense, onDeleted }: { expense: Expense; onDeleted: () => void }) {
  const { t, i18n } = useTranslation();
  const { me, can } = useSession();
  const client = useQueryClient();
  const siteName = useSiteName();
  const dialog = useActionDialog();
  const editor = useEditorModal('expense-edit');
  const decision = useActionModal('expense-decision');
  const pay = useActionModal('expense-payment');
  const mine = expense.requester_id === me.id;
  const s = expense.status;
  const due = expense.amount_cents - (expense.paid_cents ?? 0);
  const refresh = async (e: Expense) => {
    client.setQueryData(financeKeys.detail('expenses', e.id), e);
    await client.invalidateQueries({ queryKey: financeKeys.list('expenses') });
  };
  const canEdit = capable(expense, 'edit', mine && (s === 'draft' || s === 'submitted'));
  const canSubmit = canEdit && capable(expense, 'submit', s === 'draft');
  const canDelete = capable(expense, 'delete', mine && (s === 'draft' || s === 'rejected'));
  const canDecide = capable(
    expense,
    'approve',
    s === 'submitted' && can(Permissions.expenseApprove) && !mine,
  );
  const canPay = capable(
    expense,
    'record_payment',
    s === 'approved' && paymentAccess(can).record && due > 0,
  );
  const receipts = expense.receipt_file_ids ?? [];

  return (
    <div className="flex flex-col gap-6">
      <ActionRow>
        {canSubmit && (
          <Button
            size="sm"
            iconLeading={Send01}
            onPress={() =>
              dialog.ask({
                title: t('finance.expenses.submit'),
                confirmLabel: t('finance.expenses.submit'),
                success: t('finance.expenses.submitted'),
                run: async () => refresh(await moveExpense(expense.id, 'submit')),
              })
            }
          >
            {t('finance.expenses.submit')}
          </Button>
        )}
        {canDecide && (
          <Button size="sm" iconLeading={CheckCircle} onPress={() => decision.open()}>
            {t('finance.purchases.decision')}
          </Button>
        )}
        {canPay && (
          <Button color="secondary" size="sm" onPress={() => pay.open()}>
            {t('finance.expenses.reimburse')}
          </Button>
        )}
        {canEdit && (
          <Button
            color="secondary"
            size="sm"
            iconLeading={Edit01}
            onPress={() => editor.open({ doc: expense.id })}
          >
            {t('common.edit')}
          </Button>
        )}
        {canDelete && (
          <Button
            color="secondary-destructive"
            size="sm"
            iconLeading={Trash01}
            onPress={() =>
              dialog.ask({
                title: t('finance.expenses.deleteConfirm'),
                confirmLabel: t('common.delete'),
                destructive: true,
                success: t('finance.deleted'),
                run: async () => {
                  await deleteExpense(expense.id);
                  await client.invalidateQueries({ queryKey: financeKeys.list('expenses') });
                },
                onDone: onDeleted,
              })
            }
          >
            {t('common.delete')}
          </Button>
        )}
      </ActionRow>
      {s === 'submitted' && can(Permissions.expenseApprove) && mine && (
        <Callout>{t('finance.expenses.noSelfApproval')}</Callout>
      )}
      <DetailList
        items={[
          {
            label: t('finance.expenses.requester'),
            value: <MemberName id={expense.requester_id} />,
          },
          { label: t('finance.fields.site'), value: siteName(expense.site_id) },
          { label: t('finance.fields.date'), value: formatDate(expense.date, i18n.language) },
          {
            label: t('finance.expenses.category'),
            value: t(`finance.expenses.categories.${expense.category}`),
          },
          {
            label: t('finance.expenses.amount'),
            value: (
              <>
                <Money cents={expense.amount_cents} /> ({t('finance.expenses.vatOf')}{' '}
                <Money cents={expense.vat_cents} />)
              </>
            ),
          },
          { label: t('finance.expenses.reimbursed'), value: <Money cents={expense.paid_cents} /> },
          expense.decision_comment && {
            label: t('finance.comment'),
            value: expense.decision_comment,
          },
        ]}
      />
      <PanelSection title={t('finance.expenses.receipts')}>
        {receipts.length === 0 ? (
          <p className="text-sm text-tertiary">{t('finance.expenses.noReceipt')}</p>
        ) : (
          <ActionRow>
            {receipts.map((f, i) => (
              <FileButton key={f} id={f} label={t('finance.expenses.openReceipt', { n: i + 1 })} />
            ))}
          </ActionRow>
        )}
      </PanelSection>
      {dialog.element}
      {canDecide && decision.isOpen && (
        <DecisionModal
          title={t('finance.purchases.decision')}
          decide={async (action, comment) =>
            refresh(await moveExpense(expense.id, action, comment))
          }
          onClose={decision.close}
        />
      )}
      {canPay && pay.isOpen && (
        <PaymentFormModal
          site={expense.site_id}
          allocation={{ kind: 'expense', id: expense.id, amount_cents: due }}
          incoming={false}
          title={t('finance.expenses.reimburse')}
          onClose={pay.close}
        />
      )}
    </div>
  );
}
