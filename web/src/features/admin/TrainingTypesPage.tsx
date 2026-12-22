import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import {
  createTrainingType,
  deleteTrainingType,
  listTrainingTypes,
  updateTrainingType,
} from '../../api/members';
import type { TrainingType, TrainingTypeInput } from '../../api/memberTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { FormModal } from '../../components/form/FormModal';
import { TextAreaField, TextInput } from '../../components/form/fields';
import { bindFields, useFormValues } from '../../components/form/formValues';
import { useFormSave } from '../../components/form/useFormSave';
import { usePagedList } from '../../lib/usePagedList';
import { SiteField, useSiteName } from '../common/SiteField';
import { memberKeys } from '../members/queries';
import { AdminHeader } from './AdminLayout';
import { useItemEditor } from './useItemEditor';

const EMPTY: TrainingTypeInput = { name: '', description: '', validity_days: 0, site: '' };

/** Training types editor (validity in days, 0 = no expiry). */
export function TrainingTypesPage() {
  const { t } = useTranslation();
  const siteName = useSiteName();
  const queryKey = memberKeys.trainingTypes();
  const list = usePagedList([...queryKey, 'page'], {}, listTrainingTypes, { limit: null });
  const editor = useItemEditor<TrainingType>({
    name: 'training-type',
    rows: list.query.data?.items,
    remove: deleteTrainingType,
    queryKey,
    texts: ({ name }) => ({
      title: t('trainingTypes.delete'),
      description: t('trainingTypes.deleteConfirm', { name }),
      deleted: t('trainingTypes.deleted'),
    }),
  });

  const columns: Column<TrainingType>[] = [
    { id: 'name', header: t('trainingTypes.name'), isRowHeader: true, cell: (tt) => tt.name },
    {
      id: 'validity',
      header: t('trainingTypes.validityDays'),
      cell: (tt) =>
        tt.validity_days > 0
          ? t('trainingTypes.validity', { count: tt.validity_days })
          : t('trainingTypes.noExpiry'),
    },
    {
      id: 'site',
      header: t('members.fields.site'),
      hideBelow: 'sm',
      cell: (tt) => (tt.site ? siteName(tt.site) : t('ui.filters.allSites')),
    },
    {
      id: 'description',
      header: t('trainingTypes.description'),
      hideBelow: 'lg',
      cell: (tt) => (
        <span className="line-clamp-2 max-w-[max(24rem,40cqi)]">{tt.description || '—'}</span>
      ),
    },
  ];

  return (
    <section aria-labelledby="admin-trainingTypes-title" data-ui>
      <AdminHeader
        section="trainingTypes"
        actions={
          <Button iconLeading={Plus} onPress={editor.add}>
            {t('trainingTypes.add')}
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
        label={t('admin.sections.trainingTypes')}
        columns={columns}
        getRowId={(tt) => tt.id}
        empty={<EmptyState compact title={t('trainingTypes.empty')} />}
        onRowAction={editor.edit}
        rowActions={editor.rowActions}
      />
      {editor.form && (
        <TrainingTypeFormModal
          key={editor.form.key}
          type={editor.form.item}
          onClose={editor.form.onClose}
        />
      )}
    </section>
  );
}

/** Client-side validation of a training type. */
export function validateTrainingType(v: TrainingTypeInput): Record<string, string> {
  const found: Record<string, string> = {};
  if (!v.name.trim()) found.name = 'required';
  else if (v.name.trim().length > 96) found.name = 'max';
  if ((v.description ?? '').length > 2000) found.description = 'max';
  if (!Number.isInteger(v.validity_days) || v.validity_days < 0 || v.validity_days > 3650) {
    found.validity_days = 'range';
  }
  return found;
}

function TrainingTypeFormModal({ type, onClose }: { type?: TrainingType; onClose: () => void }) {
  const { t } = useTranslation();
  const [values, set] = useFormValues<TrainingTypeInput>(type ?? EMPTY);
  const { errors, modal } = useFormSave({
    validate: () => ({
      input: { ...values, name: values.name.trim(), site: values.site || undefined },
      errors: validateTrainingType(values),
    }),
    save: (input) => (type ? updateTrainingType(type.id, input) : createTrainingType(input)),
    invalidate: [memberKeys.trainingTypes()],
    onSaved: onClose,
  });
  const field = bindFields(values, set, errors);

  return (
    <FormModal
      {...modal}
      onClose={onClose}
      title={type ? t('trainingTypes.edit') : t('trainingTypes.add')}
    >
      <TextInput label={t('trainingTypes.name')} {...field('name')} maxLength={96} isRequired />
      <div className="grid @md:grid-cols-2 gap-4">
        <TextInput
          label={t('trainingTypes.validityDays')}
          hint={t('trainingTypes.validityHint')}
          type="number"
          inputMode="numeric"
          value={String(values.validity_days)}
          onChange={(v) => set({ validity_days: v === '' ? 0 : Number(v) })}
          error={errors.validity_days}
        />
        <SiteField
          allowAll={t('ui.filters.allSites')}
          value={values.site ?? ''}
          onChange={(site) => set({ site })}
          error={errors.site}
        />
      </div>
      <TextAreaField
        label={t('trainingTypes.description')}
        value={values.description ?? ''}
        onChange={(description) => set({ description })}
        rows={3}
        maxLength={2000}
        error={errors.description}
      />
    </FormModal>
  );
}
