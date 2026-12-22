import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { createStatus, deleteStatus, listStatuses, updateStatus } from '../../api/members';
import type { Status, StatusInput } from '../../api/memberTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { FormModal } from '../../components/form/FormModal';
import { CheckboxField, TextInput } from '../../components/form/fields';
import { bindFields, useFormValues } from '../../components/form/formValues';
import { useFormSave } from '../../components/form/useFormSave';
import { StatusBadge } from '../../components/StatusBadge';
import { PATTERNS } from '../../lib/forms';
import { usePagedList } from '../../lib/usePagedList';
import { memberKeys } from '../members/queries';
import { AdminHeader } from './AdminLayout';
import { useItemEditor } from './useItemEditor';

const EMPTY: StatusInput = { key: '', label: '', label_en: '', auto_renew: true, position: 0 };

/** Membership statuses editor (key immutable, delete only when unused). */
export function StatusesPage() {
  const { t, i18n } = useTranslation();
  const list = usePagedList([...memberKeys.statuses(), 'page'], {}, listStatuses, { limit: 50 });
  const rows = list.query.data?.items.toSorted((a, b) => a.position - b.position);
  const editor = useItemEditor<Status>({
    name: 'status',
    rows,
    remove: deleteStatus,
    queryKey: memberKeys.statuses(),
    texts: (s) => ({
      title: t('statuses.delete'),
      description: t('statuses.deleteConfirm', { key: s.key }),
      deleted: t('statuses.deleted'),
    }),
  });

  const columns: Column<Status>[] = [
    { id: 'key', header: t('statuses.key'), cell: (s) => <code>{s.key}</code> },
    {
      id: 'label',
      header: t('statuses.label'),
      isRowHeader: true,
      cell: (s) => (i18n.language === 'en' && s.label_en ? s.label_en : s.label),
    },
    {
      id: 'renew',
      header: t('statuses.autoRenew'),
      hideBelow: 'sm',
      cell: (s) => (
        <StatusBadge tone={s.auto_renew ? 'success' : 'gray'}>
          {s.auto_renew ? t('members.import.yes') : t('members.import.no')}
        </StatusBadge>
      ),
    },
    { id: 'position', header: t('statuses.position'), hideBelow: 'md', cell: (s) => s.position },
  ];

  return (
    <section aria-labelledby="admin-statuses-title" data-ui>
      <AdminHeader
        section="statuses"
        actions={
          <Button iconLeading={Plus} onPress={editor.add}>
            {t('statuses.add')}
          </Button>
        }
      />
      {editor.removeError && (
        <div className="mb-4">
          <ProblemAlert error={editor.removeError} />
        </div>
      )}
      <DataTable
        {...list}
        rows={rows}
        label={t('admin.sections.statuses')}
        columns={columns}
        getRowId={(s) => s.id}
        onRowAction={editor.edit}
        rowActions={editor.rowActions}
      />
      {editor.form && (
        <StatusFormModal
          key={editor.form.key}
          status={editor.form.item}
          onClose={editor.form.onClose}
        />
      )}
    </section>
  );
}

/** Client-side validation of a status. */
export function validateStatus(v: StatusInput, isNew: boolean): Record<string, string> {
  const found: Record<string, string> = {};
  if (isNew && !PATTERNS.statusKey.test(v.key)) found.key = 'format';
  if (!v.label.trim()) found.label = 'required';
  if (!Number.isInteger(v.position)) found.position = 'invalid';
  return found;
}

function StatusFormModal({ status, onClose }: { status?: Status; onClose: () => void }) {
  const { t } = useTranslation();
  const [values, set] = useFormValues<StatusInput>(status ?? EMPTY);
  const { errors, modal } = useFormSave({
    validate: () => ({
      input: { ...values, label: values.label.trim(), label_en: values.label_en?.trim() },
      errors: validateStatus(values, !status),
    }),
    save: (input) => {
      if (!status) return createStatus(input);
      const { key: _key, ...patch } = input;
      return updateStatus(status.id, patch);
    },
    invalidate: [memberKeys.statuses()],
    onSaved: onClose,
  });
  const field = bindFields(values, set, errors);

  return (
    <FormModal {...modal} onClose={onClose} title={status ? t('statuses.edit') : t('statuses.add')}>
      <TextInput
        label={t('statuses.key')}
        hint={t('statuses.keyHint')}
        {...field('key')}
        maxLength={32}
        isDisabled={Boolean(status)}
        isRequired
      />
      <div className="grid @md:grid-cols-2 gap-4">
        <TextInput label={t('statuses.labelFr')} {...field('label')} isRequired />
        <TextInput
          label={t('statuses.labelEn')}
          value={values.label_en ?? ''}
          onChange={(label_en) => set({ label_en })}
          error={errors.label_en}
        />
      </div>
      <TextInput
        label={t('statuses.position')}
        type="number"
        inputMode="numeric"
        value={String(values.position)}
        onChange={(v) => set({ position: v === '' ? 0 : Number(v) })}
        error={errors.position}
      />
      <CheckboxField
        label={t('statuses.autoRenewHint')}
        checked={values.auto_renew}
        onChange={(auto_renew) => set({ auto_renew })}
      />
    </FormModal>
  );
}
