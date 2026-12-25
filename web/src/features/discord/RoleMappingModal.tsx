import { Checkbox } from '@ui/base/checkbox/checkbox';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { deleteRoleMapping, putRoleMapping } from '../../api/discord';
import type { DiscordRole, Guild } from '../../api/discordTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { FormModal } from '../../components/form/FormModal';
import { useFormSave } from '../../components/form/useFormSave';
import { Notice } from '../../components/Notice';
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
  const [selected, setSelected] = useState(props.selected);
  const { modal } = useFormSave<readonly string[], unknown>({
    validate: () => ({ input: selected }),
    save: (ids) =>
      ids.length === 0
        ? deleteRoleMapping(guild.id, intranetRoleId)
        : putRoleMapping(guild.id, intranetRoleId, [...ids]),
    invalidate: [discordKeys.mappings(guild.id)],
    success: t('discord.mappings.saved'),
    onSaved: onClose,
  });

  return (
    <FormModal
      onSubmit={modal.onSubmit}
      isSubmitting={modal.isSubmitting}
      onClose={() => !modal.isSubmitting && onClose()}
      title={t('discord.mappings.editTitle', { name: intranetRoleName ?? '' })}
      description={t('discord.mappings.editLead', { guild: guild.name })}
      submitLabel={t('common.save')}
    >
      {roles.some((r) => !r.assignable) && (
        <Notice role="note">{t('discord.mappings.blockedHint')}</Notice>
      )}
      {roles.length === 0 ? (
        <p className="text-tertiary text-sm">{t('discord.mappings.noDiscordRoles')}</p>
      ) : (
        <fieldset className="flex flex-col gap-3">
          <legend className="sr-only">{t('discord.mappings.discordRoles')}</legend>
          {roles.map((role) => {
            const reason = blockedReason(role);
            const checked = selected.includes(role.id);
            return (
              <Checkbox
                key={role.id}
                label={<RoleBadge role={role} />}
                hint={reason && t(`discord.mappings.blocked.${reason}`)}
                aria-label={role.name}
                isSelected={checked}
                // A role that became unassignable can still be removed from the mapping.
                isDisabled={Boolean(reason) && !checked}
                onChange={(on) =>
                  setSelected(on ? [...selected, role.id] : selected.filter((id) => id !== role.id))
                }
              />
            );
          })}
        </fieldset>
      )}
      {modal.error && <ProblemAlert error={modal.error} />}
    </FormModal>
  );
}
