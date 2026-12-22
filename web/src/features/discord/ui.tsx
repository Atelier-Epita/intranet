import { Avatar } from '@ui/base/avatar/avatar';
import { cx } from '@ui/utils/cx';
import type { DiscordRole, Guild } from '../../api/discordTypes';
import { initials } from '../../app/UserMenu';
import { roleColor } from './queries';

/** Guild icon, initials when the guild has none. */
export function GuildIcon({ guild }: { guild: Guild }) {
  return (
    <Avatar
      size="sm"
      src={guild.icon_url || undefined}
      alt={guild.name}
      initials={initials(guild.name)}
      className="shrink-0"
    />
  );
}

/** Discord role pill with its colour dot. */
export function RoleBadge({ role }: { role: DiscordRole }) {
  const color = roleColor(role.color);
  return (
    <span className="inline-flex max-w-full items-center gap-1.5 rounded-full bg-primary px-2 py-0.5 font-medium text-secondary text-xs ring-1 ring-secondary ring-inset">
      <span
        aria-hidden="true"
        className={cx('size-2 shrink-0 rounded-full', !color && 'bg-fg-quaternary')}
        style={color ? { backgroundColor: color } : undefined}
      />
      <span className="truncate">{role.name}</span>
    </span>
  );
}
