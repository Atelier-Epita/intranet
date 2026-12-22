import { useMutation, useQueryClient } from '@tanstack/react-query';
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
import { FormModal } from '../../components/form/FormModal';
import { SelectField } from '../../components/form/fields';
import { useFormSave } from '../../components/form/useFormSave';
import { useConfirmDelete } from '../../components/overlay/ConfirmDialog';
import { StatusBadge } from '../../components/StatusBadge';
import { toast } from '../../components/toast';
import { formatDate, isoDay } from '../../lib/dates';
import { pastDate } from '../../lib/forms';
import { Permissions } from '../../lib/permissions';
import { usePagedList } from '../../lib/usePagedList';
import { useMemberSubForm } from './overlays';
import { memberKeys, useTrainingTypes } from './queries';

/** Training validations (indicative only) with validation and revocation. */
export function TrainingsTab({ memberId }: { memberId: string }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const confirmDelete = useConfirmDelete();
  const form = useMemberSubForm('member-training');
  const key = memberKeys.sub(memberId, 'trainings');
  const list = usePagedList(
    key,
    {},
    (page, signal) => listMemberTrainings(memberId, page, signal),
    { limit: null },
  );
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
    const ok = await confirmDelete(
      t('members.trainings.revoke'),
      t('members.trainings.revokeConfirm', { name: v.training_name }),
      t('members.trainings.revoke'),
    );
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
        {...list}
        getRowId={(v) => v.id}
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
      />
      {canValidate && form.isOpen && <ValidateModal memberId={memberId} onClose={form.close} />}
    </div>
  );
}

/** Validation date error: optional, never in the future. */
export function validationDateError(date: string): string | undefined {
  return date && (date > isoDay(new Date()) || pastDate(date)) ? 'past' : undefined;
}

function ValidateModal({ memberId, onClose }: { memberId: string; onClose: () => void }) {
  const { t } = useTranslation();
  const types = useTrainingTypes();
  const [training, setTraining] = useState('');
  const [date, setDate] = useState('');
  const { errors, modal } = useFormSave({
    validate: () => ({
      input: date ? new Date(`${date}T12:00:00Z`).toISOString() : '',
      errors: {
        training_id: training ? undefined : 'required',
        validated_at: validationDateError(date),
      },
    }),
    save: (validatedAt) => validateTraining(memberId, training, validatedAt || undefined),
    invalidate: [memberKeys.sub(memberId, 'trainings')],
    success: t('members.trainings.validated'),
    onSaved: onClose,
  });

  return (
    <FormModal
      onClose={onClose}
      title={t('members.trainings.validate')}
      {...modal}
      submitLabel={t('members.trainings.validate')}
    >
      <SelectField
        label={t('members.trainings.type')}
        value={training}
        onChange={setTraining}
        options={(types.data ?? []).map((tt) => ({ id: tt.id, label: tt.name }))}
        error={errors.training_id}
        isRequired
      />
      <DateField
        label={t('members.trainings.date')}
        hint={t('members.trainings.dateHint')}
        value={date}
        onChange={setDate}
        max={isoDay(new Date())}
        error={errors.validated_at}
      />
    </FormModal>
  );
}
