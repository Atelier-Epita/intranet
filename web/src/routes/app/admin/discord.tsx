import { createFileRoute } from '@tanstack/react-router';
import { guardAny } from '../../../app/guard';
import { parseAdminSearch } from '../../../features/admin/overlays';
import { DiscordAdminPage } from '../../../features/discord/DiscordAdminPage';
import { memberHead } from '../../../lib/head';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/admin/discord')({
  head: memberHead('admin.sections.discord'),
  beforeLoad: guardAny([Permissions.discordGuildRead, Permissions.discordGuildAuthorize]),
  validateSearch: parseAdminSearch,
  component: DiscordAdminPage,
});
