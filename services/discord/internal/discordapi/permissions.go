package discordapi

import "github.com/disgoorg/disgo/discord"

// privileged is the set of permissions that make a role administrative or moderating: such a
// role is never assigned by the bot, whatever the mapping says.
const privileged = discord.PermissionAdministrator | discord.PermissionManageGuild | discord.PermissionManageRoles |
	discord.PermissionManageChannels | discord.PermissionManageWebhooks | discord.PermissionManageGuildExpressions |
	discord.PermissionManageEvents | discord.PermissionManageThreads | discord.PermissionManageNicknames |
	discord.PermissionBanMembers | discord.PermissionKickMembers | discord.PermissionModerateMembers |
	discord.PermissionMentionEveryone | discord.PermissionManageMessages | discord.PermissionViewAuditLog

// PrivilegedPermissions is the bit set of administration and moderation permissions.
const PrivilegedPermissions = int64(privileged)

// Privileged reports whether the role carries an administration or moderation permission.
func (r Role) Privileged() bool { return r.Permissions&PrivilegedPermissions != 0 }
