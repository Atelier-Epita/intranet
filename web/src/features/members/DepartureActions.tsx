import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { useTranslation } from 'react-i18next';
import { deleteMember, restoreMember } from '../../api/members';
import type { Member } from '../../api/memberTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { useConfirm } from '../../components/overlay/ConfirmDialog';
import { toast } from '../../components/toast';
import { Permissions } from '../../lib/permissions';
import { useMemberPanel } from './overlays';
import { memberKeys, memberName } from './queries';

/** Departure (15-day soft delete), restore and permission-gated forced erasure. */
export function DepartureActions({ member }: { member: Member }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const confirm = useConfirm();
  const panel = useMemberPanel();
  const update = (m: Member) => {
    client.setQueryData(memberKeys.detail(member.id), m);
    void client.invalidateQueries({ queryKey: memberKeys.lists() });
  };
  const depart = useMutation({
    mutationFn: () => deleteMember(member.id),
    onSuccess: (m) => {
      update(m);
      toast.success(t('members.departure.started'));
    },
  });
  const restore = useMutation({
    mutationFn: () => restoreMember(member.id),
    onSuccess: (m) => {
      update(m);
      toast.success(t('members.departure.restored'));
    },
  });
  const erase = useMutation({
    mutationFn: () => deleteMember(member.id, true),
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: memberKeys.all });
      toast.success(t('members.departure.erased'));
      panel.close();
    },
  });

  const canDelete = can(Permissions.membersDelete);
  const canForce = can(Permissions.membersForceDelete);
  if (member.erased || (!canDelete && !canForce)) return null;
  const error = depart.error ?? restore.error ?? erase.error;
  const name = memberName(member);

  async function onDepart() {
    const ok = await confirm({
      title: t('members.departure.start'),
      description: t('members.departure.startMessage'),
      confirmLabel: t('members.departure.start'),
      destructive: true,
    });
    if (ok) depart.mutate();
  }

  async function onErase() {
    const ok = await confirm({
      title: t('members.departure.force'),
      description: t('members.departure.forceMessage'),
      confirmLabel: t('members.departure.force'),
      destructive: true,
      typeToConfirm: name,
    });
    if (ok) erase.mutate();
  }

  return (
    <section
      aria-labelledby="member-departure-title"
      className="flex flex-col gap-3 rounded-xl p-4 ring-1 ring-error_subtle"
    >
      <h3 id="member-departure-title" className="font-semibold text-md text-primary">
        {t('members.departure.title')}
      </h3>
      <div className="flex flex-wrap gap-3">
        {canDelete && !member.deleted_at && (
          <Button
            color="secondary-destructive"
            size="sm"
            onPress={onDepart}
            isLoading={depart.isPending}
          >
            {t('members.departure.start')}
          </Button>
        )}
        {canDelete && member.deleted_at && (
          <Button
            color="secondary"
            size="sm"
            onPress={() => restore.mutate()}
            isLoading={restore.isPending}
          >
            {t('members.departure.restore')}
          </Button>
        )}
        {canForce && (
          <Button
            color="primary-destructive"
            size="sm"
            onPress={onErase}
            isLoading={erase.isPending}
          >
            {t('members.departure.force')}
          </Button>
        )}
      </div>
      {error ? <ProblemAlert error={error} /> : null}
    </section>
  );
}
