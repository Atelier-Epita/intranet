import { createFileRoute } from '@tanstack/react-router';
import { LinkCallbackPage, parseLinkCallbackSearch } from '../../features/discord/LinkCallbackPage';

/** Discord account linking redirect (`DISCORD_REDIRECT_URL`). */
export const Route = createFileRoute('/app/profile_/discord/callback')({
  validateSearch: parseLinkCallbackSearch,
  component: Callback,
});

function Callback() {
  return <LinkCallbackPage search={Route.useSearch()} />;
}
