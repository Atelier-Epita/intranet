import { createFileRoute, redirect } from '@tanstack/react-router';

/** Legacy device page: redirects to the device slide-out of the list. */
export const Route = createFileRoute('/app/devices/$deviceId')({
  beforeLoad: ({ params }) => {
    throw redirect({
      to: '/app/devices',
      search: { panel: 'device', id: params.deviceId },
      replace: true,
    });
  },
});
