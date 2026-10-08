import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Link, useNavigate } from '@tanstack/react-router';
import { useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { deleteExpense, type ExpenseAction, getExpense, moveExpense } from '../../api/financeOps';
import type { Expense, ExpenseInput } from '../../api/financeOpsTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { ConfirmAction } from '../../components/ConfirmAction';
import { formatDate } from '../../lib/dates';
import { serverFieldErrors } from '../../lib/forms';
import { Permissions } from '../../lib/permissions';
import { MemberName } from '../projects/MemberName';
import { capable, paymentAccess } from './access';
import { Money, SensitiveHint, StatusBadge } from './common';
import { ExpenseForm, expenseValues } from './ExpenseForm';
import { saveExpense } from './ExpenseFormPage';
import { FileLink } from './FileLink';
import { PaymentForm } from './PaymentForm';
import { financeKeys } from './queries';

/** Expense claim: details, receipts, submission, approval (not by the requester), reimbursement. */
export function ExpenseDetailPage({ id }: { id: string }) {
  const { t } = useTranslation();
  const query = useQuery({
    queryKey: financeKeys.detail('expenses', id),
    queryFn: ({ signal }) => getExpense(id, signal),
  });
  return (
    <section aria-labelledby="expense-title">
      <p>
        <Link to="/app/finance/expenses">{t('finance.backToList')}</Link>
      </p>
      <QueryState query={query} lines={6}>
        {(e) => <ExpenseView key={e.version} expense={e} />}
      </QueryState>
    </section>
  );
}

function ExpenseView({ expense }: { expense: Expense }) {
  const { t, i18n } = useTranslation();
  const { me, can } = useSession();
  const client = useQueryClient();
  const navigate = useNavigate();
  const id = useId();
  const [comment, setComment] = useState('');
  const [editing, setEditing] = useState(false);
  const [paying, setPaying] = useState(false);
  const [initial] = useState(() => expenseValues(expense, i18n.language));
  const refresh = (e: Expense) => {
    client.setQueryData(financeKeys.detail('expenses', e.id), e);
    void client.invalidateQueries({ queryKey: financeKeys.list('expenses') });
  };
  const move = useMutation({
    mutationFn: (action: ExpenseAction) =>
      moveExpense(expense.id, action, comment.trim() || undefined),
    onSuccess: refresh,
  });
  const save = useMutation({
    mutationFn: (a: { input: ExpenseInput; photo: File | null; submit: boolean }) =>
      saveExpense(expense, a.input, a.photo, a.submit),
    onSuccess: refresh,
  });
  const remove = useMutation({
    mutationFn: () => deleteExpense(expense.id),
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: financeKeys.list('expenses') });
      await navigate({ to: '/app/finance/expenses' });
    },
  });
  const mine = expense.requester_id === me.id;
  const s = expense.status;
  const lang = i18n.language;
  const due = expense.amount_cents - (expense.paid_cents ?? 0);
  return (
    <>
      <div className="page-header">
        <h2 id="expense-title">{expense.title}</h2>
        <StatusBadge kind="expense" status={s} />
      </div>
      <dl className="dl">
        <div className="dl-row">
          <dt>{t('finance.expenses.requester')}</dt>
          <dd>
            <MemberName id={expense.requester_id} />
          </dd>
        </div>
        <div className="dl-row">
          <dt>{t('finance.fields.date')}</dt>
          <dd>{formatDate(expense.date, lang)}</dd>
        </div>
        <div className="dl-row">
          <dt>{t('finance.expenses.category')}</dt>
          <dd>{t(`finance.expenses.categories.${expense.category}`)}</dd>
        </div>
        <div className="dl-row">
          <dt>{t('finance.expenses.amount')}</dt>
          <dd>
            <Money cents={expense.amount_cents} /> ({t('finance.expenses.vatOf')}{' '}
            <Money cents={expense.vat_cents} />)
          </dd>
        </div>
        <div className="dl-row">
          <dt>{t('finance.expenses.reimbursed')}</dt>
          <dd>
            <Money cents={expense.paid_cents} />
          </dd>
        </div>
      </dl>
      {expense.decision_comment && (
        <p>
          {t('finance.comment')} : {expense.decision_comment}
        </p>
      )}
      <h3>{t('finance.expenses.receipts')}</h3>
      {(expense.receipt_file_ids ?? []).length === 0 ? (
        <p className="muted">{t('finance.expenses.noReceipt')}</p>
      ) : (
        <ul className="list-plain">
          {(expense.receipt_file_ids ?? []).map((f, i) => (
            <li key={f}>
              <FileLink id={f} label={t('finance.expenses.openReceipt', { n: i + 1 })} />
            </li>
          ))}
        </ul>
      )}
      {capable(expense, 'edit', mine && (s === 'draft' || s === 'submitted')) && !editing && (
        <div className="actions">
          {capable(expense, 'submit', s === 'draft') && (
            <button
              type="button"
              className="button button-primary"
              disabled={move.isPending}
              onClick={() => move.mutate('submit')}
            >
              {t('finance.expenses.submit')}
            </button>
          )}
          <button type="button" className="button" onClick={() => setEditing(true)}>
            {t('common.edit')}
          </button>
        </div>
      )}
      {editing && (
        <>
          {s === 'submitted' && <p className="warning">{t('finance.expenses.editWarning')}</p>}
          <ExpenseForm
            initial={initial}
            receipts={expense.receipt_file_ids}
            siteLocked
            serverErrors={serverFieldErrors(save.error)}
            pending={save.isPending}
            error={save.error}
            onSubmit={(input, photo, submit) =>
              save.mutate({ input: { ...input, site_id: expense.site_id }, photo, submit })
            }
          />
        </>
      )}
      {capable(expense, 'delete', mine && (s === 'draft' || s === 'rejected')) && (
        <ConfirmAction
          danger
          label={t('common.delete')}
          message={t('finance.expenses.deleteConfirm')}
          onConfirm={() => remove.mutateAsync()}
        />
      )}
      {capable(
        expense,
        'approve',
        s === 'submitted' && can(Permissions.expenseApprove) && !mine,
      ) && (
        <fieldset className="section">
          <legend>{t('finance.purchases.decision')}</legend>
          <SensitiveHint />
          <label htmlFor={`${id}-comment`}>{t('finance.comment')}</label>
          <textarea
            id={`${id}-comment`}
            className="input"
            rows={2}
            maxLength={1000}
            value={comment}
            onChange={(e) => setComment(e.target.value)}
          />
          <div className="actions">
            <button
              type="button"
              className="button button-primary"
              disabled={move.isPending}
              onClick={() => move.mutate('approve')}
            >
              {t('finance.purchases.approve')}
            </button>
            <button
              type="button"
              className="button button-danger"
              disabled={move.isPending}
              onClick={() => move.mutate('refuse')}
            >
              {t('finance.purchases.refuse')}
            </button>
          </div>
        </fieldset>
      )}
      {s === 'submitted' && can(Permissions.expenseApprove) && mine && (
        <p className="muted">{t('finance.expenses.noSelfApproval')}</p>
      )}
      {capable(
        expense,
        'record_payment',
        s === 'approved' && paymentAccess(can).record && due > 0,
      ) && (
        <>
          {!paying && (
            <button type="button" className="button" onClick={() => setPaying(true)}>
              {t('finance.expenses.reimburse')}
            </button>
          )}
          {paying && (
            <PaymentForm
              site={expense.site_id}
              allocation={{ kind: 'expense', id: expense.id, amount_cents: due }}
              incoming={false}
              onDone={() => setPaying(false)}
            />
          )}
        </>
      )}
      {[move, remove].map((m, i) =>
        // biome-ignore lint/suspicious/noArrayIndexKey: fixed list of mutations
        m.isError ? <ProblemAlert key={i} error={m.error} /> : null,
      )}
    </>
  );
}
