import { useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { getMember, updateMember } from '../../api/members';
import type { Member } from '../../api/memberTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { FormModal } from '../../components/form/FormModal';
import { useFormSave } from '../../components/form/useFormSave';
import { useSetLang } from '../../components/PrefsProvider';
import { Skeleton } from '../../components/Skeleton';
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
  const { me } = useSession();
  const setLang = useSetLang();
  const [initial] = useState(() => valuesOf(member));
  const [values, setValues] = useState(initial);
  const { errors, modal } = useFormSave({
    validate: () => ({
      input: toPatch(values, initial, mode, privateLoaded),
      errors: validateMember(values, mode),
    }),
    save: async (patch) => {
      const saved = await updateMember(member.id, patch);
      client.setQueryData(memberKeys.detail(member.id), { ...saved, private: undefined });
      if (member.id === me.id && patch.locale) setLang?.(patch.locale);
    },
    invalidate: [memberKeys.all],
    onSaved: onClose,
  });

  return (
    <FormModal onClose={onClose} title={t('members.edit.title')} size="lg" {...modal}>
      {!privateLoaded && <p className="text-sm text-tertiary">{t('members.edit.privateHint')}</p>}
      <MemberFormFields
        mode={mode}
        values={values}
        onChange={setValues}
        errors={errors}
        showPrivate={privateLoaded}
      />
    </FormModal>
  );
}

/**
 * Edition modal of a member opened from the list or the details: uses the private fields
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
    <FormModal onClose={onClose} title={t('members.edit.title')} onSubmit={() => undefined}>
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
