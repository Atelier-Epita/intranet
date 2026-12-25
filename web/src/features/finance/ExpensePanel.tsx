import { Button } from '@ui/base/buttons/button';
import { CheckCircle, Edit01, Send01, Trash01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { deleteExpense, getExpense, moveExpense } from '../../api/financeOps';
import type { Expense } from '../../api/financeOpsTypes';
import { useSession } from '../../app/SessionContext';
import { ActionBar } from '../../components/ActionBar';
import { DocModal } from '../../components/overlay/DocModal';
import { useActionDialog } from '../../components/overlay/useActionDialog';
import { formatDate } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { useSiteName } from '../common/SiteField';
import { MemberName } from '../projects/MemberName';
import { capable, paymentAccess } from './access';
import { DecisionModal } from './DecisionModal';
import { useDocModal, useFinancePanel } from './overlays';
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
} from './ui';
import { useStoreDoc } from './useStoreDoc';

/** Expense claim details (`?panel=expense&id=…`). */
export function ExpensePanel() {
  const { t } = useTranslation();
  const panel = useFinancePanel('expense');
  return (
    <DocModal
      panel={panel}
      queryKey={(id) => financeKeys.detail('expenses', id)}
      load={getExpense}
      title={(e) => e?.title ?? t('finance.sections.expenses')}
      status={(e) => <FinanceStatus kind="expense" status={e.status} />}
      size="lg"
      lines={6}
    >
      {(expense) => <ExpenseDetails expense={expense} onDeleted={panel.close} />}
    </DocModal>
  );
}

function ExpenseDetails({ expense, onDeleted }: { expense: Expense; onDeleted: () => void }) {
  const { t, i18n } = useTranslation();
  const { me, can } = useSession();
  const store = useStoreDoc('expenses');
  const siteName = useSiteName();
  const dialog = useActionDialog();
  const editor = useDocModal('expense-edit');
  const decision = useDocModal('expense-decision');
  const pay = useDocModal('expense-payment');
  const mine = expense.requester_id === me.id;
  const s = expense.status;
  const due = expense.amount_cents - (expense.paid_cents ?? 0);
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
      <ActionBar>
        {canSubmit && (
          <Button
            size="sm"
            iconLeading={Send01}
            onPress={() =>
              dialog.ask({
                title: t('finance.expenses.submit'),
                confirmLabel: t('finance.expenses.submit'),
                success: t('finance.expenses.submitted'),
                run: async () => store(await moveExpense(expense.id, 'submit')),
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
              dialog.askDelete({
                title: t('finance.expenses.deleteConfirm'),
                run: () => deleteExpense(expense.id),
                invalidate: financeKeys.list('expenses'),
                onDone: onDeleted,
              })
            }
          >
            {t('common.delete')}
          </Button>
        )}
      </ActionBar>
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
          <p className="text-tertiary text-sm">{t('finance.expenses.noReceipt')}</p>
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
          version={expense.version}
          decide={async (action, decision) =>
            store(await moveExpense(expense.id, action, decision))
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
