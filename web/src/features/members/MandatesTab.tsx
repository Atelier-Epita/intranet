import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createMandate, deleteMandate, listMandates } from '../../api/members';
import type { Mandate } from '../../api/memberTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { DateField } from '../../components/form/DateField';
import { mergeFieldErrors } from '../../components/form/errors';
import { FormModal } from '../../components/form/FormModal';
import { TextInput } from '../../components/form/fields';
import { useConfirm } from '../../components/overlay/ConfirmDialog';
import { toast } from '../../components/toast';
import { formatDate } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { useMemberSubForm } from './overlays';
import { memberKeys } from './queries';

/** Bureau mandates of a member. */
export function MandatesTab({ memberId }: { memberId: string }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const confirm = useConfirm();
  const form = useMemberSubForm('member-mandate');
  const pager = useCursorPagination(memberId);
  const key = memberKeys.sub(memberId, 'mandates');
  const query = useQuery({
    queryKey: [...key, pager.cursor],
    queryFn: ({ signal }) => listMandates(memberId, { cursor: pager.cursor }, signal),
    placeholderData: keepPreviousData,
  });
  const remove = useMutation({
    mutationFn: (id: string) => deleteMandate(memberId, id),
    onSuccess: () => {
      toast.success(t('members.mandates.deleted'));
      return client.invalidateQueries({ queryKey: key });
    },
  });
  const canEdit = can(Permissions.membersUpdate);
  const date = (d?: string) => formatDate(d, i18n.language);
  const columns: Column<Mandate>[] = [
    {
      id: 'position',
      header: t('members.mandates.position'),
      isRowHeader: true,
      cell: (m) => m.position,
    },
    { id: 'starts_on', header: t('members.mandates.starts_on'), cell: (m) => date(m.starts_on) },
    { id: 'ends_on', header: t('members.mandates.ends_on'), cell: (m) => date(m.ends_on) || '—' },
  ];

  async function onDelete(m: Mandate) {
    const ok = await confirm({
      title: t('members.mandates.deleteTitle'),
      description: t('members.mandates.deleteConfirm', { position: m.position }),
      confirmLabel: t('common.delete'),
      destructive: true,
    });
    if (ok) remove.mutate(m.id);
  }

  return (
    <div className="flex flex-col gap-4">
      {canEdit && (
        <div>
          <Button size="sm" iconLeading={Plus} onPress={() => form.open({ sub: 'new' })}>
            {t('members.mandates.add')}
          </Button>
        </div>
      )}
      {remove.isError && <ProblemAlert error={remove.error} />}
      <DataTable
        label={t('members.tabs.mandates')}
        columns={columns}
        rows={query.data?.items}
        getRowId={(m) => m.id}
        isLoading={query.isPending}
        error={query.error}
        onRetry={() => query.refetch()}
        empty={<EmptyState compact title={t('members.mandates.empty')} />}
        rowActions={
          canEdit
            ? (m) => [
                {
                  id: 'delete',
                  label: t('common.delete'),
                  destructive: true,
                  onAction: () => void onDelete(m),
                },
              ]
            : undefined
        }
        pagination={pager.props(query.data?.next_cursor)}
      />
      {canEdit && form.isOpen && <MandateModal memberId={memberId} onClose={form.close} />}
    </div>
  );
}

const EMPTY = { position: '', starts_on: '', ends_on: '' };

/** Client-side validation of a mandate. */
export function validateMandate(v: typeof EMPTY): Record<string, string> {
  const found: Record<string, string> = {};
  if (!v.position.trim()) found.position = 'required';
  else if (v.position.trim().length > 64) found.position = 'max';
  if (!v.starts_on) found.starts_on = 'required';
  if (v.ends_on && v.starts_on && v.ends_on < v.starts_on) found.ends_on = 'gtefield';
  return found;
}

function MandateModal({ memberId, onClose }: { memberId: string; onClose: () => void }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const [values, setValues] = useState(EMPTY);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const mutation = useMutation({
    mutationFn: () =>
      createMandate(memberId, {
        position: values.position.trim(),
        starts_on: values.starts_on,
        ends_on: values.ends_on || undefined,
      }),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: memberKeys.sub(memberId, 'mandates') });
      toast.success(t('members.mandates.added'));
      onClose();
    },
  });
  const fieldErrors = mergeFieldErrors(errors, mutation.error);

  function submit() {
    const found = validateMandate(values);
    setErrors(found);
    if (Object.keys(found).length === 0) mutation.mutate();
  }

  return (
    <FormModal
      isOpen
      onOpenChange={(open) => !open && onClose()}
      title={t('members.mandates.add')}
      onSubmit={submit}
      isSubmitting={mutation.isPending}
      error={mutation.error}
      submitLabel={t('members.mandates.add')}
    >
      <TextInput
        label={t('members.mandates.position')}
        value={values.position}
        onChange={(position) => setValues({ ...values, position })}
        maxLength={64}
        error={fieldErrors.position}
        isRequired
      />
      <div className="grid gap-4 sm:grid-cols-2">
        <DateField
          label={t('members.mandates.starts_on')}
          value={values.starts_on}
          onChange={(starts_on) => setValues({ ...values, starts_on })}
          error={fieldErrors.starts_on}
          isRequired
        />
        <DateField
          label={t('members.mandates.ends_on')}
          value={values.ends_on}
          onChange={(ends_on) => setValues({ ...values, ends_on })}
          error={fieldErrors.ends_on}
        />
      </div>
    </FormModal>
  );
}
