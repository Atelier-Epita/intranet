import { createFileRoute, redirect } from '@tanstack/react-router';

/** Legacy registration page: redirects to the registration modal of the devices list. */
export const Route = createFileRoute('/app/devices/new')({
  beforeLoad: () => {
    throw redirect({ to: '/app/devices', search: { modal: 'device-new' }, replace: true });
  },
});
