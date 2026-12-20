import { Avatar } from '@ui/base/avatar/avatar';
import { cx } from '@ui/utils/cx';
import type { DiscordRole, Guild } from '../../api/discordTypes';
import { roleColor } from './queries';

/** Up to two initials of a name ("Atelier Maker" → "AM"). */
export function initialsOf(name: string): string {
  return name
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((word) => word[0]?.toUpperCase() ?? '')
    .join('');
}

/** Guild icon, initials when the guild has none. */
export function GuildIcon({ guild, size = 'md' }: { guild: Guild; size?: 'sm' | 'md' | 'lg' }) {
  return (
    <Avatar
      size={size}
      src={guild.icon_url || undefined}
      alt={guild.name}
      initials={initialsOf(guild.name)}
      className="shrink-0"
    />
  );
}

/** Discord role pill with its colour dot. */
export function RoleBadge({ role, className }: { role: DiscordRole; className?: string }) {
  const color = roleColor(role.color);
  return (
    <span
      className={cx(
        'inline-flex max-w-full items-center gap-1.5 rounded-full bg-primary px-2 py-0.5 font-medium text-secondary text-xs ring-1 ring-secondary ring-inset',
        className,
      )}
    >
      <span
        aria-hidden="true"
        className={cx('size-2 shrink-0 rounded-full', !color && 'bg-fg-quaternary')}
        style={color ? { backgroundColor: color } : undefined}
      />
      <span className="truncate">{role.name}</span>
    </span>
  );
}
