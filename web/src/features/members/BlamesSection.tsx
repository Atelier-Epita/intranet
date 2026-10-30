import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { useTranslation } from 'react-i18next';
import { adjustMemberBlames } from '../../api/members';
import type { Member } from '../../api/memberTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { toast } from '../../components/toast';
import { Permissions } from '../../lib/permissions';
import { memberKeys } from './queries';

/** Staff can view their counter; only admins can adjust it. */
export function BlamesSection({ member }: { member: Member }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const count = member.blame_count ?? 0;
  const manage = can(Permissions.blamesManage);
  const mutation = useMutation({
    mutationFn: (delta: 1 | -1) => adjustMemberBlames(member.id, delta),
    onSuccess: (updated) => {
      client.setQueryData(memberKeys.detail(member.id), updated);
      void client.invalidateQueries({ queryKey: memberKeys.lists() });
      void client.invalidateQueries({ queryKey: memberKeys.sub(member.id, 'history') });
      toast.success(t('members.blames.saved'));
    },
  });

  return (
    <section aria-labelledby="member-blames-title" className="flex flex-col gap-3">
      <h3 id="member-blames-title" className="font-semibold text-md text-primary">
        {t('members.blames.title')}
      </h3>
      <p className="text-primary text-sm" aria-live="polite">
        {t('members.blames.count', { count })}
      </p>
      {manage && (
        <div className="flex flex-wrap gap-2">
          <Button
            color="secondary"
            size="sm"
            onPress={() => mutation.mutate(-1)}
            isDisabled={mutation.isPending || count === 0}
          >
            {t('members.blames.remove')}
          </Button>
          <Button
            color="secondary"
            size="sm"
            onPress={() => mutation.mutate(1)}
            isDisabled={mutation.isPending || count >= 9999}
          >
            {t('members.blames.add')}
          </Button>
        </div>
      )}
      {manage && mutation.isError && <ProblemAlert error={mutation.error} />}
    </section>
  );
}
