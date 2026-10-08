import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useState } from 'react';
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
import { mergeFieldErrors } from '../../components/form/errors';
import { FormModal } from '../../components/form/FormModal';
import { SelectField, TextAreaField, TextInput } from '../../components/form/fields';
import { useConfirm } from '../../components/overlay/ConfirmDialog';
import { toast } from '../../components/toast';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { memberKeys, useSites } from '../members/queries';
import { AdminHeader } from './AdminLayout';
import { useItemModal } from './overlays';

const EMPTY: TrainingTypeInput = { name: '', description: '', validity_days: 0, site: '' };
const ALL = '__all';

/** Training types editor (validity in days, 0 = no expiry). */
export function TrainingTypesPage() {
  const { t } = useTranslation();
  const client = useQueryClient();
  const confirm = useConfirm();
  const sites = useSites();
  const form = useItemModal('training-type');
  const pager = useCursorPagination();
  const query = useQuery({
    queryKey: [...memberKeys.trainingTypes(), 'page', pager.cursor],
    queryFn: ({ signal }) => listTrainingTypes({ cursor: pager.cursor }, signal),
    placeholderData: keepPreviousData,
  });
  const remove = useMutation({
    mutationFn: deleteTrainingType,
    onSuccess: () => {
      toast.success(t('trainingTypes.deleted'));
      return client.invalidateQueries({ queryKey: memberKeys.trainingTypes() });
    },
  });
  const rows = query.data?.items;
  const editing = form.id && form.id !== 'new' ? rows?.find((x) => x.id === form.id) : undefined;

  async function onDelete(tt: TrainingType) {
    const ok = await confirm({
      title: t('trainingTypes.delete'),
      description: t('trainingTypes.deleteConfirm', { name: tt.name }),
      confirmLabel: t('common.delete'),
      destructive: true,
    });
    if (ok) remove.mutate(tt.id);
  }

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
      cell: (tt) =>
        tt.site
          ? (sites.data?.find((s) => s.id === tt.site)?.name ?? tt.site)
          : t('trainingTypes.allSites'),
    },
    {
      id: 'description',
      header: t('trainingTypes.description'),
      hideBelow: 'lg',
      cell: (tt) => <span className="line-clamp-2 max-w-96">{tt.description || '—'}</span>,
    },
  ];

  return (
    <section aria-labelledby="admin-trainingTypes-title" data-ui>
      <AdminHeader
        section="trainingTypes"
        actions={
          <Button iconLeading={Plus} onPress={() => form.open({ item: 'new' })}>
            {t('trainingTypes.add')}
          </Button>
        }
      />
      {remove.isError && (
        <div className="mb-4">
          <ProblemAlert error={remove.error} />
        </div>
      )}
      <DataTable
        label={t('admin.sections.trainingTypes')}
        columns={columns}
        rows={rows}
        getRowId={(tt) => tt.id}
        isLoading={query.isPending}
        error={query.error}
        onRetry={() => query.refetch()}
        empty={<EmptyState compact title={t('trainingTypes.empty')} />}
        onRowAction={(tt) => form.open({ item: tt.id })}
        rowActions={(tt) => [
          { id: 'edit', label: t('common.edit'), onAction: () => form.open({ item: tt.id }) },
          {
            id: 'delete',
            label: t('common.delete'),
            destructive: true,
            onAction: () => void onDelete(tt),
          },
        ]}
        pagination={pager.props(query.data?.next_cursor)}
      />
      {form.isOpen && (form.id === 'new' || editing) && (
        <TrainingTypeFormModal key={form.id} type={editing} onClose={form.close} />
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
  const client = useQueryClient();
  const sites = useSites();
  const [values, setValues] = useState<TrainingTypeInput>(type ?? EMPTY);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const mutation = useMutation({
    mutationFn: () => {
      const body = { ...values, name: values.name.trim(), site: values.site || undefined };
      return type ? updateTrainingType(type.id, body) : createTrainingType(body);
    },
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: memberKeys.trainingTypes() });
      toast.success(t('common.saved'));
      onClose();
    },
  });
  const fieldErrors = mergeFieldErrors(errors, mutation.error);
  const set = (patch: Partial<TrainingTypeInput>) => setValues({ ...values, ...patch });

  function submit() {
    const found = validateTrainingType(values);
    setErrors(found);
    if (Object.keys(found).length === 0) mutation.mutate();
  }

  return (
    <FormModal
      isOpen
      onOpenChange={(open) => !open && onClose()}
      title={type ? t('trainingTypes.edit') : t('trainingTypes.add')}
      onSubmit={submit}
      isSubmitting={mutation.isPending}
      error={mutation.error}
    >
      <TextInput
        label={t('trainingTypes.name')}
        value={values.name}
        onChange={(name) => set({ name })}
        maxLength={96}
        error={fieldErrors.name}
        isRequired
      />
      <div className="grid gap-4 sm:grid-cols-2">
        <TextInput
          label={t('trainingTypes.validityDays')}
          hint={t('trainingTypes.validityHint')}
          type="number"
          inputMode="numeric"
          value={String(values.validity_days)}
          onChange={(v) => set({ validity_days: v === '' ? 0 : Number(v) })}
          error={fieldErrors.validity_days}
        />
        <SelectField
          label={t('members.fields.site')}
          value={values.site || ALL}
          onChange={(site) => set({ site: site === ALL ? '' : site })}
          options={[
            { id: ALL, label: t('trainingTypes.allSites') },
            ...(sites.data ?? []).map((s) => ({ id: s.id, label: s.name })),
          ]}
          error={fieldErrors.site}
        />
      </div>
      <TextAreaField
        label={t('trainingTypes.description')}
        value={values.description ?? ''}
        onChange={(description) => set({ description })}
        rows={3}
        maxLength={2000}
        error={fieldErrors.description}
      />
    </FormModal>
  );
}
