import { createFileRoute } from '@tanstack/react-router';
import { ProfilePage } from '../../features/profile/ProfilePage';
import { parseProfileSearch } from '../../features/profile/search';
import { memberHead } from '../../lib/head';

export const Route = createFileRoute('/app/profile')({
  head: memberHead('profile.title'),
  validateSearch: parseProfileSearch,
  component: ProfilePage,
});
