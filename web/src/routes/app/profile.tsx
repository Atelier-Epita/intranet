import { createFileRoute } from '@tanstack/react-router';
import { ProfilePage, parseProfileSearch } from '../../features/profile/ProfilePage';

export const Route = createFileRoute('/app/profile')({
  validateSearch: parseProfileSearch,
  component: ProfilePage,
});
