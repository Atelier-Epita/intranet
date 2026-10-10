import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createStatus, deleteStatus, listStatuses, updateStatus } from '../../api/members';
import type { Status, StatusInput } from '../../api/memberTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { mergeFieldErrors } from '../../components/form/errors';
import { FormModal } from '../../components/form/FormModal';
import { CheckboxField, TextInput } from '../../components/form/fields';
import { useConfirm } from '../../components/overlay/ConfirmDialog';
import { StatusBadge } from '../../components/StatusBadge';
import { toast } from '../../components/toast';
import { PATTERNS } from '../../lib/forms';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { memberKeys } from '../members/queries';
import { AdminHeader } from './AdminLayout';
import { useItemModal } from './overlays';

const EMPTY: StatusInput = { key: '', label: '', label_en: '', auto_renew: true, position: 0 };

/** Membership statuses editor (key immutable, delete only when unused). */
export function StatusesPage() {
  const { t, i18n } = useTranslation();
  const client = useQueryClient();
  const confirm = useConfirm();
  const form = useItemModal('status');
  const pager = useCursorPagination();
  const query = useQuery({
    queryKey: [...memberKeys.statuses(), 'page', pager.cursor],
    queryFn: ({ signal }) => listStatuses({ cursor: pager.cursor, limit: 50 }, signal),
    placeholderData: keepPreviousData,
  });
  const remove = useMutation({
    mutationFn: deleteStatus,
    onSuccess: () => {
      toast.success(t('statuses.deleted'));
      return client.invalidateQueries({ queryKey: memberKeys.statuses() });
    },
  });
  const rows = query.data && [...query.data.items].sort((a, b) => a.position - b.position);
  const editing = form.id && form.id !== 'new' ? rows?.find((s) => s.id === form.id) : undefined;

  async function onDelete(s: Status) {
    const ok = await confirm({
      title: t('statuses.delete'),
      description: t('statuses.deleteConfirm', { key: s.key }),
      confirmLabel: t('common.delete'),
      destructive: true,
    });
    if (ok) remove.mutate(s.id);
  }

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
          <Button iconLeading={Plus} onPress={() => form.open({ item: 'new' })}>
            {t('statuses.add')}
          </Button>
        }
      />
      {remove.isError && (
        <div className="mb-4">
          <ProblemAlert error={remove.error} />
        </div>
      )}
      <DataTable
        label={t('admin.sections.statuses')}
        columns={columns}
        rows={rows}
        getRowId={(s) => s.id}
        isLoading={query.isPending}
        error={query.error}
        onRetry={() => query.refetch()}
        onRowAction={(s) => form.open({ item: s.id })}
        rowActions={(s) => [
          { id: 'edit', label: t('common.edit'), onAction: () => form.open({ item: s.id }) },
          {
            id: 'delete',
            label: t('common.delete'),
            destructive: true,
            onAction: () => void onDelete(s),
          },
        ]}
        pagination={pager.props(query.data?.next_cursor)}
      />
      {form.isOpen && (form.id === 'new' || editing) && (
        <StatusFormModal key={form.id} status={editing} onClose={form.close} />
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
  const client = useQueryClient();
  const [values, setValues] = useState<StatusInput>(status ?? EMPTY);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const mutation = useMutation({
    mutationFn: () => {
      const body = { ...values, label: values.label.trim(), label_en: values.label_en?.trim() };
      if (!status) return createStatus(body);
      const { key: _key, ...patch } = body;
      return updateStatus(status.id, patch);
    },
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: memberKeys.statuses() });
      toast.success(t('common.saved'));
      onClose();
    },
  });
  const fieldErrors = mergeFieldErrors(errors, mutation.error);
  const set = (patch: Partial<StatusInput>) => setValues({ ...values, ...patch });

  function submit() {
    const found = validateStatus(values, !status);
    setErrors(found);
    if (Object.keys(found).length === 0) mutation.mutate();
  }

  return (
    <FormModal
      isOpen
      onOpenChange={(open) => !open && onClose()}
      title={status ? t('statuses.edit') : t('statuses.add')}
      onSubmit={submit}
      isSubmitting={mutation.isPending}
      error={mutation.error}
    >
      <TextInput
        label={t('statuses.key')}
        hint={t('statuses.keyHint')}
        value={values.key}
        onChange={(key) => set({ key })}
        maxLength={32}
        isDisabled={Boolean(status)}
        error={fieldErrors.key}
        isRequired
      />
      <div className="grid gap-4 sm:grid-cols-2">
        <TextInput
          label={t('statuses.labelFr')}
          value={values.label}
          onChange={(label) => set({ label })}
          error={fieldErrors.label}
          isRequired
        />
        <TextInput
          label={t('statuses.labelEn')}
          value={values.label_en ?? ''}
          onChange={(label_en) => set({ label_en })}
          error={fieldErrors.label_en}
        />
      </div>
      <TextInput
        label={t('statuses.position')}
        type="number"
        inputMode="numeric"
        value={String(values.position)}
        onChange={(v) => set({ position: v === '' ? 0 : Number(v) })}
        error={fieldErrors.position}
      />
      <CheckboxField
        label={t('statuses.autoRenewHint')}
        checked={values.auto_renew}
        onChange={(auto_renew) => set({ auto_renew })}
      />
    </FormModal>
  );
}
