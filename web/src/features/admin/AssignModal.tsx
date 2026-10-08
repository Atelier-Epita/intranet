import { useMutation } from '@tanstack/react-query';
import { ButtonUtility } from '@ui/base/buttons/button-utility';
import { XClose } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { assignRole } from '../../api/authz';
import { listMembers } from '../../api/members';
import type { Member } from '../../api/memberTypes';
import { AsyncPicker } from '../../components/form/AsyncPicker';
import { FormModal } from '../../components/form/FormModal';
import { toast } from '../../components/toast';
import { memberKeys, memberName } from '../members/queries';

export interface AssignModalProps {
  roleId: string;
  onClose: () => void;
  onAssigned: () => void;
}

/** Assigns a role to members picked one by one (search as you type). */
export function AssignModal({ roleId, onClose, onAssigned }: AssignModalProps) {
  const { t } = useTranslation();
  const [picked, setPicked] = useState<Member[]>([]);
  const [error, setError] = useState<string>();
  const mutation = useMutation({
    mutationFn: () =>
      assignRole(
        roleId,
        picked.map((m) => ({ kind: 'user', id: m.id })),
      ),
    onSuccess: () => {
      toast.success(t('assignments.assigned', { count: picked.length }));
      onAssigned();
    },
  });

  function submit() {
    if (picked.length === 0) return setError('required');
    setError(undefined);
    mutation.mutate();
  }

  return (
    <FormModal
      isOpen
      onOpenChange={(open) => !open && onClose()}
      title={t('assignments.add')}
      onSubmit={submit}
      isSubmitting={mutation.isPending}
      error={mutation.error}
      submitLabel={t('assignments.assign', { count: picked.length })}
    >
      <AsyncPicker<Member>
        // Remounted after each pick: the search field is cleared for the next member.
        key={picked.length}
        label={t('assignments.searchMembers')}
        placeholder={t('members.searchPlaceholder')}
        value=""
        onChange={(_, m) => {
          if (m && !picked.some((p) => p.id === m.id)) setPicked([...picked, m]);
        }}
        search={async (q, signal) => (await listMembers({ q, limit: 10 }, signal)).items}
        queryKey={[...memberKeys.lists(), 'picker']}
        getId={(m) => m.id}
        getLabel={memberName}
        getDescription={(m) => m.workspace_email}
        error={error}
      />
      {picked.length > 0 && (
        <ul aria-label={t('assignments.picked')} className="flex flex-wrap gap-2">
          {picked.map((m) => (
            <li
              key={m.id}
              className="flex items-center gap-1 rounded-full bg-secondary py-1 pr-1 pl-3 text-primary text-sm ring-1 ring-secondary"
            >
              {memberName(m)}
              <ButtonUtility
                size="xs"
                color="tertiary"
                icon={XClose}
                tooltip={`${t('common.remove')} ${memberName(m)}`}
                onPress={() => setPicked(picked.filter((p) => p.id !== m.id))}
              />
            </li>
          ))}
        </ul>
      )}
    </FormModal>
  );
}
