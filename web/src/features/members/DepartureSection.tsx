import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useNavigate } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import { deleteMember, restoreMember } from '../../api/members';
import type { Member } from '../../api/memberTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { ConfirmAction } from '../../components/ConfirmAction';
import { Permissions } from '../../lib/permissions';
import { memberKeys } from './queries';

/** Departure (15-day soft delete), restore and permission-gated forced erasure. */
export function DepartureSection({ member }: { member: Member }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const navigate = useNavigate();
  const update = (m: Member) => {
    client.setQueryData(memberKeys.detail(member.id), m);
    void client.invalidateQueries({ queryKey: memberKeys.lists() });
  };
  const depart = useMutation({ mutationFn: () => deleteMember(member.id), onSuccess: update });
  const restore = useMutation({ mutationFn: () => restoreMember(member.id), onSuccess: update });
  const erase = useMutation({
    mutationFn: () => deleteMember(member.id, true),
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: memberKeys.all });
      await navigate({ to: '/app/membres' });
    },
  });

  const canDelete = can(Permissions.membersDelete);
  const canForce = can(Permissions.membersForceDelete);
  if (member.erased || (!canDelete && !canForce)) return null;
  const error = depart.error ?? restore.error ?? erase.error;
  const name = member.display_name || `${member.first_name} ${member.last_name}`;

  return (
    <section className="section" aria-labelledby="departure-title">
      <h2 id="departure-title">{t('members.departure.title')}</h2>
      <div className="actions">
        {canDelete && !member.deleted_at && (
          <ConfirmAction
            label={t('members.departure.start')}
            message={<p>{t('members.departure.startMessage')}</p>}
            onConfirm={() => depart.mutateAsync().catch(() => undefined)}
          />
        )}
        {canDelete && member.deleted_at && (
          <button
            type="button"
            className="button"
            disabled={restore.isPending}
            onClick={() => restore.mutate()}
          >
            {t('members.departure.restore')}
          </button>
        )}
        {canForce && (
          <ConfirmAction
            danger
            label={t('members.departure.force')}
            message={<p className="warning">{t('members.departure.forceMessage')}</p>}
            confirmText={name}
            onConfirm={() => erase.mutateAsync().catch(() => undefined)}
          />
        )}
      </div>
      {error && <ProblemAlert error={error} />}
    </section>
  );
}
