import { useMutation, useQueryClient } from '@tanstack/react-query';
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
import { FormModal } from '../../components/form/FormModal';
import { TextInput } from '../../components/form/fields';
import { useFormSave } from '../../components/form/useFormSave';
import { useConfirmDelete } from '../../components/overlay/ConfirmDialog';
import { toast } from '../../components/toast';
import { formatDate } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { usePagedList } from '../../lib/usePagedList';
import { useMemberSubForm } from './overlays';
import { memberKeys } from './queries';

/** Bureau mandates of a member. */
export function MandatesTab({ memberId }: { memberId: string }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const confirmDelete = useConfirmDelete();
  const form = useMemberSubForm('member-mandate');
  const key = memberKeys.sub(memberId, 'mandates');
  const list = usePagedList(key, {}, (page, signal) => listMandates(memberId, page, signal), {
    limit: null,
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
    const ok = await confirmDelete(
      t('members.mandates.deleteTitle'),
      t('members.mandates.deleteConfirm', { position: m.position }),
    );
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
        {...list}
        getRowId={(m) => m.id}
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
  const [values, setValues] = useState(EMPTY);
  const { errors, modal } = useFormSave({
    validate: () => ({
      input: {
        position: values.position.trim(),
        starts_on: values.starts_on,
        ends_on: values.ends_on || undefined,
      },
      errors: validateMandate(values),
    }),
    save: (input) => createMandate(memberId, input),
    invalidate: [memberKeys.sub(memberId, 'mandates')],
    success: t('members.mandates.added'),
    onSaved: onClose,
  });

  return (
    <FormModal
      onClose={onClose}
      title={t('members.mandates.add')}
      {...modal}
      submitLabel={t('members.mandates.add')}
    >
      <TextInput
        label={t('members.mandates.position')}
        value={values.position}
        onChange={(position) => setValues({ ...values, position })}
        maxLength={64}
        error={errors.position}
        isRequired
      />
      <div className="grid @md:grid-cols-2 gap-4">
        <DateField
          label={t('members.mandates.starts_on')}
          value={values.starts_on}
          onChange={(starts_on) => setValues({ ...values, starts_on })}
          error={errors.starts_on}
          isRequired
        />
        <DateField
          label={t('members.mandates.ends_on')}
          value={values.ends_on}
          onChange={(ends_on) => setValues({ ...values, ends_on })}
          error={errors.ends_on}
        />
      </div>
    </FormModal>
  );
}
