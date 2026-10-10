import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { getMember, updateMember } from '../../api/members';
import type { Member } from '../../api/memberTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { mergeFieldErrors } from '../../components/form/errors';
import { FormModal } from '../../components/form/FormModal';
import { Skeleton } from '../../components/Skeleton';
import { toast } from '../../components/toast';
import { Permissions } from '../../lib/permissions';
import { MemberFormFields } from './MemberFormFields';
import { type MemberFormMode, toPatch, validateMember, valuesOf } from './memberForm';
import { memberKeys } from './queries';

export interface MemberEditFormProps {
  member: Member;
  /** The private fields are part of `member` and may be edited. */
  privateLoaded: boolean;
  mode: Exclude<MemberFormMode, 'create'>;
  onClose: () => void;
}

/** Profile edition form in a modal; only changed fields are sent. */
export function MemberEditForm({ member, privateLoaded, mode, onClose }: MemberEditFormProps) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const [initial] = useState(() => valuesOf(member));
  const [values, setValues] = useState(initial);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const mutation = useMutation({
    mutationFn: () => updateMember(member.id, toPatch(values, initial, mode, privateLoaded)),
    onSuccess: (m) => {
      client.setQueryData(memberKeys.detail(member.id), { ...m, private: undefined });
      void client.invalidateQueries({ queryKey: memberKeys.all });
      toast.success(t('common.saved'));
      onClose();
    },
  });
  const fieldErrors = mergeFieldErrors(errors, mutation.error);

  function submit() {
    const found = validateMember(values, mode);
    setErrors(found);
    if (Object.keys(found).length === 0) mutation.mutate();
  }

  return (
    <FormModal
      isOpen
      onOpenChange={(open) => !open && onClose()}
      title={t('members.edit.title')}
      size="lg"
      onSubmit={submit}
      isSubmitting={mutation.isPending}
      error={mutation.error}
    >
      {!privateLoaded && <p className="text-sm text-tertiary">{t('members.edit.privateHint')}</p>}
      <MemberFormFields
        mode={mode}
        values={values}
        onChange={setValues}
        errors={fieldErrors}
        showPrivate={privateLoaded}
      />
    </FormModal>
  );
}

/**
 * Edition modal of a member opened from the list or the slide-out: uses the private fields
 * when they were already revealed (never fetches them on its own).
 */
export function MemberEditModal({ memberId, onClose }: { memberId: string; onClose: () => void }) {
  const { t } = useTranslation();
  const { me, can } = useSession();
  const client = useQueryClient();
  const query = useQuery({
    queryKey: memberKeys.detail(memberId),
    queryFn: ({ signal }) => getMember(memberId, false, signal),
  });
  const revealed = client.getQueryData<Member>(memberKeys.sub(memberId, 'private'));
  const mode = can(Permissions.membersUpdate) ? 'admin' : 'self';
  if (query.data && (mode === 'admin' || me.id === memberId)) {
    return (
      <MemberEditForm
        member={revealed ?? query.data}
        privateLoaded={Boolean(revealed)}
        mode={mode}
        onClose={onClose}
      />
    );
  }
  return (
    <FormModal
      isOpen
      onOpenChange={(open) => !open && onClose()}
      title={t('members.edit.title')}
      onSubmit={() => undefined}
    >
      {query.isError ? (
        <ProblemAlert error={query.error} onRetry={() => query.refetch()} />
      ) : query.data ? (
        <p role="alert" className="text-error-primary text-sm">
          {t('problem.forbidden')}
        </p>
      ) : (
        <Skeleton lines={6} />
      )}
    </FormModal>
  );
}
