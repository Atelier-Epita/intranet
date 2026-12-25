import { useMutation } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Camera01 } from '@untitledui/icons';
import { type FormEvent, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { getExpense } from '../../api/financeOps';
import { EXPENSE_CATEGORIES, type Expense, type ExpenseInput } from '../../api/financeOpsTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { DateField } from '../../components/form/DateField';
import { mergeFieldErrors } from '../../components/form/errors';
import { FileUpload } from '../../components/form/FileUpload';
import { SelectField, TextInput } from '../../components/form/fields';
import { bindFields, useFormValues } from '../../components/form/formValues';
import { LoadedForm } from '../../components/form/LoadedForm';
import { AppModal } from '../../components/overlay/AppModal';
import { PhotoCamera } from '../../components/PhotoCamera';
import { toast } from '../../components/toast';
import { hasLiveCamera } from '../../lib/camera';
import { SiteField } from '../common/SiteField';
import { ProjectPicker } from '../projects/ProjectPicker';
import type { EditorProps } from './DocumentListPage';
import { expenseInput, expenseValues, saveExpense } from './expenseForm';
import { financeKeys, today } from './queries';
import { Callout } from './ui';
import { useStoreDoc } from './useStoreDoc';

/** Expense claim editor with a receipt photo (camera or file), saved as draft or submitted. */
export function ExpenseFormModal({ id, ...props }: EditorProps) {
  const { t } = useTranslation();
  return (
    <LoadedForm
      id={id}
      queryKey={(docId) => financeKeys.detail('expenses', docId)}
      load={getExpense}
      onClose={props.onClose}
      title={t('common.edit')}
    >
      {(expense) => <ExpenseForm expense={expense} {...props} />}
    </LoadedForm>
  );
}

function ExpenseForm({
  expense,
  onClose,
  onCreated,
}: Omit<EditorProps, 'id'> & { expense?: Expense }) {
  const { t, i18n } = useTranslation();
  const store = useStoreDoc('expenses');
  const formId = useId();
  const [v, set] = useFormValues(() => expenseValues(expense, i18n.language));
  const [photo, setPhoto] = useState<File | null>(null);
  const [camera, setCamera] = useState(false);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const save = useMutation({
    mutationFn: (a: { submit: boolean; input: ExpenseInput }) =>
      saveExpense(expense, a.input, photo, a.submit),
    onSuccess: (saved, a) => {
      void store(saved);
      toast.success(t(a.submit ? 'finance.expenses.submitted' : 'common.saved'));
      if (expense) onClose();
      else onCreated(saved);
    },
  });
  const field = bindFields(v, set, mergeFieldErrors(errors, save.error));

  function send(submit: boolean) {
    const values = expense ? { ...v, site_id: expense.site_id } : v;
    const { input, errors: found } = expenseInput(values, expense?.receipt_file_ids ?? []);
    setErrors(found);
    if (input) save.mutate({ input, submit });
  }

  return (
    <AppModal
      onClose={onClose}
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
        <div className="grid gap-4 @md:grid-cols-2">
          {!expense && <SiteField defaultToMember {...field('site_id')} isRequired />}
          <TextInput
            label={t('finance.fields.title')}
            isRequired
            maxLength={200}
            {...field('title')}
          />
          <DateField label={t('finance.fields.date')} isRequired max={today()} {...field('date')} />
          <SelectField
            label={t('finance.expenses.category')}
            {...field('category')}
            options={EXPENSE_CATEGORIES.map((c) => ({
              id: c,
              label: t(`finance.expenses.categories.${c}`),
            }))}
          />
          <TextInput
            label={t('finance.expenses.amount')}
            isRequired
            inputMode="decimal"
            {...field('amount', 'amount_cents')}
          />
          <TextInput
            label={t('finance.expenses.vat')}
            inputMode="decimal"
            {...field('vat', 'vat_cents')}
          />
          <ProjectPicker
            label={t('finance.fields.project')}
            site={v.site_id || undefined}
            {...field('project_id')}
          />
        </div>
        <FileUpload
          label={t('finance.expenses.receipt')}
          value={photo}
          onChange={setPhoto}
          accept={['image/*', 'application/pdf']}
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
      {camera && (
        <PhotoCamera
          title={t('finance.expenses.cameraTitle')}
          fileName="receipt.jpg"
          pickLabel={t('camera.pick')}
          onFiles={([file]) => file && setPhoto(file)}
          onClose={() => setCamera(false)}
        />
      )}
    </AppModal>
  );
}
