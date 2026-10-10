import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listMemberTrainings, revokeTraining, validateTraining } from '../../api/members';
import type { Validation } from '../../api/memberTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { DateField } from '../../components/form/DateField';
import { mergeFieldErrors } from '../../components/form/errors';
import { FormModal } from '../../components/form/FormModal';
import { SelectField } from '../../components/form/fields';
import { useConfirm } from '../../components/overlay/ConfirmDialog';
import { StatusBadge } from '../../components/StatusBadge';
import { toast } from '../../components/toast';
import { formatDate, isoDay } from '../../lib/dates';
import { pastDate } from '../../lib/forms';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { useMemberSubForm } from './overlays';
import { memberKeys, useTrainingTypes } from './queries';

/** Training validations (indicative only) with validation and revocation. */
export function TrainingsTab({ memberId }: { memberId: string }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const confirm = useConfirm();
  const form = useMemberSubForm('member-training');
  const pager = useCursorPagination(memberId);
  const key = memberKeys.sub(memberId, 'trainings');
  const query = useQuery({
    queryKey: [...key, pager.cursor],
    queryFn: ({ signal }) => listMemberTrainings(memberId, { cursor: pager.cursor }, signal),
    placeholderData: keepPreviousData,
  });
  const revoke = useMutation({
    mutationFn: (id: string) => revokeTraining(memberId, id),
    onSuccess: () => {
      toast.success(t('members.trainings.revoked'));
      return client.invalidateQueries({ queryKey: key });
    },
  });
  const canValidate = can(Permissions.trainingsValidate);
  const date = (d?: string) => formatDate(d, i18n.language);
  const columns: Column<Validation>[] = [
    {
      id: 'name',
      header: t('members.trainings.type'),
      isRowHeader: true,
      cell: (v) => v.training_name,
    },
    {
      id: 'state',
      header: t('members.trainings.state'),
      cell: (v) => (
        <StatusBadge tone={v.active ? 'success' : 'gray'}>
          {v.active ? t('members.trainings.active') : t('members.trainings.inactive')}
        </StatusBadge>
      ),
    },
    { id: 'validated', header: t('members.trainings.date'), cell: (v) => date(v.validated_at) },
    {
      id: 'expires',
      header: t('members.trainings.expires'),
      hideBelow: 'sm',
      cell: (v) => date(v.expires_at) || '—',
    },
  ];

  async function onRevoke(v: Validation) {
    const ok = await confirm({
      title: t('members.trainings.revoke'),
      description: t('members.trainings.revokeConfirm', { name: v.training_name }),
      confirmLabel: t('members.trainings.revoke'),
      destructive: true,
    });
    if (ok) revoke.mutate(v.id);
  }

  return (
    <div className="flex flex-col gap-4">
      <p className="text-sm text-tertiary">{t('members.trainings.indicative')}</p>
      {canValidate && (
        <div>
          <Button size="sm" iconLeading={Plus} onPress={() => form.open({ sub: 'new' })}>
            {t('members.trainings.validate')}
          </Button>
        </div>
      )}
      {revoke.isError && <ProblemAlert error={revoke.error} />}
      <DataTable
        label={t('members.tabs.trainings')}
        columns={columns}
        rows={query.data?.items}
        getRowId={(v) => v.id}
        isLoading={query.isPending}
        error={query.error}
        onRetry={() => query.refetch()}
        empty={<EmptyState compact title={t('members.trainings.empty')} />}
        rowActions={
          canValidate
            ? (v) =>
                v.active
                  ? [
                      {
                        id: 'revoke',
                        label: t('members.trainings.revoke'),
                        destructive: true,
                        onAction: () => void onRevoke(v),
                      },
                    ]
                  : []
            : undefined
        }
        pagination={pager.props(query.data?.next_cursor)}
      />
      {canValidate && form.isOpen && <ValidateModal memberId={memberId} onClose={form.close} />}
    </div>
  );
}

/** Validation date error: optional, never in the future. */
export function validationDateError(date: string): string | undefined {
  if (!date) return undefined;
  if (date > isoDay(new Date())) return 'past';
  return pastDate(date) ? 'past' : undefined;
}

function ValidateModal({ memberId, onClose }: { memberId: string; onClose: () => void }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const types = useTrainingTypes();
  const [training, setTraining] = useState('');
  const [date, setDate] = useState('');
  const [errors, setErrors] = useState<Record<string, string>>({});
  const mutation = useMutation({
    mutationFn: () =>
      validateTraining(
        memberId,
        training,
        date ? new Date(`${date}T12:00:00Z`).toISOString() : undefined,
      ),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: memberKeys.sub(memberId, 'trainings') });
      toast.success(t('members.trainings.validated'));
      onClose();
    },
  });
  const fieldErrors = mergeFieldErrors(errors, mutation.error);

  function submit() {
    const found: Record<string, string> = {};
    if (!training) found.training_id = 'required';
    const dateError = validationDateError(date);
    if (dateError) found.validated_at = dateError;
    setErrors(found);
    if (Object.keys(found).length === 0) mutation.mutate();
  }

  return (
    <FormModal
      isOpen
      onOpenChange={(open) => !open && onClose()}
      title={t('members.trainings.validate')}
      onSubmit={submit}
      isSubmitting={mutation.isPending}
      error={mutation.error}
      submitLabel={t('members.trainings.validate')}
    >
      <SelectField
        label={t('members.trainings.type')}
        value={training}
        onChange={setTraining}
        options={(types.data ?? []).map((tt) => ({ id: tt.id, label: tt.name }))}
        error={fieldErrors.training_id}
        isRequired
      />
      <DateField
        label={t('members.trainings.date')}
        hint={t('members.trainings.dateHint')}
        value={date}
        onChange={setDate}
        max={isoDay(new Date())}
        error={fieldErrors.validated_at}
      />
    </FormModal>
  );
}
