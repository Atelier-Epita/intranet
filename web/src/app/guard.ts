import { redirect } from '@tanstack/react-router';
import type { Permission } from '../lib/permissions';

/** `beforeLoad` guard sending users lacking `permission` back to the dashboard. */
export function guard(permission: Permission) {
  return ({ context }: { context: { can: (permission?: string) => boolean } }) => {
    if (!context.can(permission)) throw redirect({ to: '/app' });
  };
}
