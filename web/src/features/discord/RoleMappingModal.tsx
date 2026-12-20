import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Checkbox } from '@ui/base/checkbox/checkbox';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { deleteRoleMapping, putRoleMapping } from '../../api/discord';
import type { DiscordRole, Guild } from '../../api/discordTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { Notice } from '../../components/Notice';
import { AppModal } from '../../components/overlay/AppModal';
import { toast } from '../../components/toast';
import { discordKeys } from './queries';
import { RoleBadge } from './ui';

export interface RoleMappingModalProps {
  guild: Guild;
  intranetRoleId: string;
  intranetRoleName?: string;
  /** Guild roles, highest first. */
  roles: DiscordRole[];
  selected: readonly string[];
  onClose: () => void;
}

/** Why a role cannot be given by the bot, or undefined when it can. */
export function blockedReason(role: DiscordRole): 'managed' | 'privileged' | 'above' | undefined {
  if (role.assignable) return undefined;
  if (role.managed) return 'managed';
  return role.privileged ? 'privileged' : 'above';
}

/** Picks the Discord roles given to holders of an intranet role (empty = no mapping). */
export function RoleMappingModal(props: RoleMappingModalProps) {
  const { guild, intranetRoleId, intranetRoleName, roles, onClose } = props;
  const { t } = useTranslation();
  const client = useQueryClient();
  const [selected, setSelected] = useState(() => new Set(props.selected));
  const save = useMutation({
    mutationFn: async () => {
      if (selected.size === 0) await deleteRoleMapping(guild.id, intranetRoleId);
      else await putRoleMapping(guild.id, intranetRoleId, [...selected]);
    },
    onSuccess: async () => {
      toast.success(t('discord.mappings.saved'));
      await client.invalidateQueries({ queryKey: discordKeys.mappings(guild.id) });
      onClose();
    },
  });
  const toggle = (id: string, on: boolean) =>
    setSelected((prev) => {
      const next = new Set(prev);
      if (on) next.add(id);
      else next.delete(id);
      return next;
    });
  const anyBlocked = roles.some((r) => !r.assignable);

  return (
    <AppModal
      isOpen
      onOpenChange={(open) => !open && !save.isPending && onClose()}
      title={t('discord.mappings.editTitle', { name: intranetRoleName ?? '' })}
      description={t('discord.mappings.editLead', { guild: guild.name })}
      size="md"
      footer={(close) => (
        <>
          <Button color="secondary" size="md" onPress={close} isDisabled={save.isPending}>
            {t('ui.form.cancel')}
          </Button>
          <Button
            size="md"
            isLoading={save.isPending}
            showTextWhileLoading
            onPress={() => save.mutate()}
          >
            {t('common.save')}
          </Button>
        </>
      )}
    >
      <div className="flex flex-col gap-4">
        {anyBlocked && <Notice role="note">{t('discord.mappings.blockedHint')}</Notice>}
        {roles.length === 0 ? (
          <p className="text-sm text-tertiary">{t('discord.mappings.noDiscordRoles')}</p>
        ) : (
          <fieldset className="flex flex-col gap-3">
            <legend className="sr-only">{t('discord.mappings.discordRoles')}</legend>
            {roles.map((role) => {
              const reason = blockedReason(role);
              const checked = selected.has(role.id);
              return (
                <Checkbox
                  key={role.id}
                  label={<RoleBadge role={role} />}
                  hint={reason && t(`discord.mappings.blocked.${reason}`)}
                  aria-label={role.name}
                  isSelected={checked}
                  // A role that became unassignable can still be removed from the mapping.
                  isDisabled={Boolean(reason) && !checked}
                  onChange={(on) => toggle(role.id, on)}
                />
              );
            })}
          </fieldset>
        )}
        {save.isError && <ProblemAlert error={save.error} />}
      </div>
    </AppModal>
  );
}
