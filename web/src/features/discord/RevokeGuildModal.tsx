import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useNavigate } from '@tanstack/react-router';
import { Button } from '@ui/base/buttons/button';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { getGuild, revokeGuild } from '../../api/discord';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useStepUpRetry } from '../../app/stepUp';
import { CheckboxField } from '../../components/form/fields';
import { Notice } from '../../components/Notice';
import { AppModal } from '../../components/overlay/AppModal';
import { toast } from '../../components/toast';
import { discordKeys, useRevokeModal } from './queries';

/** Revoke confirmation (`?modal=guild-revoke&item=<guild>`), optionally making the bot leave. */
export function RevokeGuildModal() {
  const modal = useRevokeModal();
  const id = modal.id ?? '';
  return (
    <AppModal
      isOpen={modal.isOpen && id !== ''}
      onOpenChange={modal.onOpenChange}
      size="sm"
      title={<RevokeTitle id={id} />}
    >
      {(close) => (modal.isOpen && id ? <RevokeForm id={id} onCancel={close} /> : null)}
    </AppModal>
  );
}

function RevokeTitle({ id }: { id: string }) {
  const { t } = useTranslation();
  const guild = useQuery({
    queryKey: discordKeys.guild(id),
    queryFn: ({ signal }) => getGuild(id, signal),
    enabled: id !== '',
  });
  return <>{t('discord.revokeTitle', { name: guild.data?.name ?? '' })}</>;
}

function RevokeForm({ id, onCancel }: { id: string; onCancel: () => void }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const navigate = useNavigate();
  const retry = useStepUpRetry();
  const [leave, setLeave] = useState(false);
  const revoke = useMutation({
    // Sensitive: on `step_up_required` the second factor dialog opens, then the call is retried.
    mutationFn: () => retry(() => revokeGuild(id, leave)),
    onSuccess: async () => {
      toast.success(t('discord.revoked'));
      client.removeQueries({ queryKey: discordKeys.guild(id) });
      await client.invalidateQueries({ queryKey: discordKeys.guilds });
      // Closes this modal and the guild slide-out underneath.
      void navigate({ to: '/app/admin/discord', search: {}, replace: true });
    },
  });
  return (
    <div className="flex flex-col gap-4">
      <p className="text-sm text-tertiary">{t('discord.revokeConfirm')}</p>
      <CheckboxField
        label={t('discord.leave')}
        hint={t('discord.leaveHint')}
        checked={leave}
        onChange={setLeave}
      />
      <Notice role="note">{t('discord.sensitive')}</Notice>
      {revoke.isError && <ProblemAlert error={revoke.error} />}
      <div className="flex flex-col-reverse gap-3 sm:flex-row sm:justify-end">
        <Button color="secondary" size="md" onPress={onCancel} isDisabled={revoke.isPending}>
          {t('ui.form.cancel')}
        </Button>
        <Button
          color="primary-destructive"
          size="md"
          isLoading={revoke.isPending}
          showTextWhileLoading
          onPress={() => revoke.mutate()}
        >
          {t('discord.revoke')}
        </Button>
      </div>
    </div>
  );
}
