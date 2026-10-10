import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Camera01 } from '@untitledui/icons';
import { type FormEvent, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { getExpense } from '../../api/financeOps';
import { EXPENSE_CATEGORIES, type Expense, type ExpenseCategory } from '../../api/financeOpsTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { DateField } from '../../components/form/DateField';
import { mergeFieldErrors } from '../../components/form/errors';
import { FileUpload } from '../../components/form/FileUpload';
import { SelectField, TextInput } from '../../components/form/fields';
import { AppModal } from '../../components/overlay/AppModal';
import { toast } from '../../components/toast';
import { hasLiveCamera } from '../../lib/camera';
import { ProjectPicker } from '../projects/ProjectPicker';
import { type ExpenseValues, expenseInput, expenseValues, saveExpense } from './expenseForm';
import { financeKeys, today } from './queries';
import { ReceiptCameraModal } from './ReceiptCameraModal';
import { Callout, SiteField } from './ui';

export interface ExpenseFormModalProps {
  /** Claim to edit; undefined to create one. */
  id?: string;
  onClose: () => void;
  onCreated: (e: Expense) => void;
}

/** Expense claim editor with a receipt photo (camera or file), saved as draft or submitted. */
export function ExpenseFormModal({ id, onClose, onCreated }: ExpenseFormModalProps) {
  const { t } = useTranslation();
  const query = useQuery({
    queryKey: financeKeys.detail('expenses', id ?? ''),
    queryFn: ({ signal }) => getExpense(id ?? '', signal),
    enabled: Boolean(id),
  });
  if (!id) return <ExpenseForm onClose={onClose} onCreated={onCreated} />;
  if (query.data)
    return <ExpenseForm expense={query.data} onClose={onClose} onCreated={onCreated} />;
  return (
    <AppModal isOpen onOpenChange={(o) => !o && onClose()} title={t('common.edit')}>
      <QueryState query={query}>{() => null}</QueryState>
    </AppModal>
  );
}

function ExpenseForm({
  expense,
  onClose,
  onCreated,
}: Omit<ExpenseFormModalProps, 'id'> & { expense?: Expense }) {
  const { t, i18n } = useTranslation();
  const client = useQueryClient();
  const formId = useId();
  const [v, setV] = useState<ExpenseValues>(() => expenseValues(expense, i18n.language));
  const [photo, setPhoto] = useState<File | null>(null);
  const [camera, setCamera] = useState(false);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const set = (patch: Partial<ExpenseValues>) => setV((cur) => ({ ...cur, ...patch }));
  const save = useMutation({
    mutationFn: (a: {
      submit: boolean;
      input: NonNullable<ReturnType<typeof expenseInput>['input']>;
    }) => saveExpense(expense, a.input, photo, a.submit),
    onSuccess: (saved, a) => {
      client.setQueryData(financeKeys.detail('expenses', saved.id), saved);
      void client.invalidateQueries({ queryKey: financeKeys.list('expenses') });
      toast.success(t(a.submit ? 'finance.expenses.submitted' : 'common.saved'));
      if (expense) onClose();
      else onCreated(saved);
    },
  });
  const all = mergeFieldErrors(errors, save.error);

  function send(submit: boolean) {
    const values = expense ? { ...v, site_id: expense.site_id } : v;
    const { input, errors: found } = expenseInput(values, expense?.receipt_file_ids ?? []);
    setErrors(found);
    if (input) save.mutate({ input, submit });
  }

  return (
    <AppModal
      isOpen
      onOpenChange={(o) => !o && onClose()}
      title={expense ? expense.title : t('finance.expenses.new')}
      size="lg"
      footer={(close) => (
        <>
          <Button color="secondary" size="md" onPress={close} isDisabled={save.isPending}>
            {t('ui.form.cancel')}
          </Button>
          <Button
            color="secondary"
            size="md"
            isDisabled={save.isPending}
            onPress={() => send(false)}
          >
            {t('finance.saveDraft')}
          </Button>
          <Button
            type="submit"
            form={formId}
            size="md"
            isLoading={save.isPending}
            showTextWhileLoading
          >
            {t('finance.expenses.submit')}
          </Button>
        </>
      )}
    >
      <form
        id={formId}
        noValidate
        className="flex flex-col gap-4"
        onSubmit={(e: FormEvent) => {
          e.preventDefault();
          send(true);
        }}
      >
        {expense?.status === 'submitted' && <Callout>{t('finance.expenses.editWarning')}</Callout>}
        <div className="grid gap-4 sm:grid-cols-2">
          {!expense && (
            <SiteField
              defaultToMember
              value={v.site_id}
              onChange={(s) => set({ site_id: s })}
              isRequired
              error={all.site_id}
            />
          )}
          <TextInput
            label={t('finance.fields.title')}
            isRequired
            maxLength={200}
            value={v.title}
            onChange={(title) => set({ title })}
            error={all.title}
          />
          <DateField
            label={t('finance.fields.date')}
            isRequired
            max={today()}
            value={v.date}
            onChange={(date) => set({ date })}
            error={all.date}
          />
          <SelectField
            label={t('finance.expenses.category')}
            value={v.category}
            onChange={(c) => set({ category: c as ExpenseCategory })}
            options={EXPENSE_CATEGORIES.map((c) => ({
              id: c,
              label: t(`finance.expenses.categories.${c}`),
            }))}
          />
          <TextInput
            label={t('finance.expenses.amount')}
            isRequired
            inputMode="decimal"
            value={v.amount}
            onChange={(amount) => set({ amount })}
            error={all.amount_cents}
          />
          <TextInput
            label={t('finance.expenses.vat')}
            inputMode="decimal"
            value={v.vat}
            onChange={(vat) => set({ vat })}
            error={all.vat_cents}
          />
          <ProjectPicker
            label={t('finance.fields.project')}
            site={v.site_id || undefined}
            value={v.project_id}
            onChange={(p) => set({ project_id: p })}
          />
        </div>
        <FileUpload
          label={t('finance.expenses.receipt')}
          value={photo}
          onChange={setPhoto}
          accept={['image/*', 'application/pdf']}
          capture="environment"
          hint={t('finance.expenses.receiptHint')}
        />
        {hasLiveCamera() && (
          <div>
            <Button
              color="secondary"
              size="sm"
              iconLeading={Camera01}
              onPress={() => setCamera(true)}
            >
              {t('camera.open')}
            </Button>
          </div>
        )}
        {save.isError && <ProblemAlert error={save.error} />}
      </form>
      {camera && <ReceiptCameraModal onCapture={setPhoto} onClose={() => setCamera(false)} />}
    </AppModal>
  );
}
