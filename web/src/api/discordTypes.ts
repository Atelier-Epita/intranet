/** Discord integration types (see `docs/specs/discord.md`). */

export interface DiscordConfig {
  enabled: boolean;
  application_id: string;
  /** Bot invite link; empty without `discord.guild.authorize` on every guild. */
  install_url: string;
}

export type GuildStatus = 'authorized' | 'pending';

export interface Guild {
  id: string;
  name: string;
  icon_url: string;
  status: GuildStatus;
  event_sync: boolean;
  authorized_at?: string;
  /** Position of the bot's highest role: only roles below it can be assigned. */
  bot_top_role_position: number;
}

export type ChannelType =
  | 'text'
  | 'voice'
  | 'category'
  | 'announcement'
  | 'stage'
  | 'forum'
  | 'other';

export interface Channel {
  id: string;
  name: string;
  type: ChannelType;
  parent_id: string;
  position: number;
}

export interface DiscordRole {
  id: string;
  name: string;
  /** RGB integer, 0 when the role has no colour. */
  color: number;
  position: number;
  managed: boolean;
  /** Carries an administration or moderation permission: never assignable. */
  privileged: boolean;
  assignable: boolean;
}

export interface DiscordMember {
  user_id: string;
  username: string;
  display_name: string;
  avatar_url: string;
  role_ids: string[];
  bot: boolean;
  /** The Discord account is linked to an intranet user. */
  linked: boolean;
}

export interface RoleMapping {
  intranet_role_id: string;
  discord_role_ids: string[];
  updated_at: string;
}

export interface SyncedEvent {
  intranet_event_id: string;
  discord_event_id: string;
  starts_at: string;
  ends_at: string;
  synced_at: string;
}

export interface DiscordLink {
  linked: boolean;
  discord_user_id?: string;
  username?: string;
  avatar_url?: string;
  linked_at?: string;
}

export interface GuildPatch {
  event_sync?: boolean;
}
