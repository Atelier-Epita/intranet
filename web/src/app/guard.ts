import { redirect } from '@tanstack/react-router';
import type { Permission } from '../lib/permissions';

/** `beforeLoad` guard sending users lacking `permission` back to the dashboard. */
export function guard(permission: Permission) {
  return ({ context }: { context: { can: (permission?: string) => boolean } }) => {
    if (!context.can(permission)) throw redirect({ to: '/app' });
  };
}

/** `beforeLoad` guard requiring at least one of `permissions`. */
export function guardAny(permissions: readonly Permission[]) {
  return ({ context }: { context: { can: (permission?: string) => boolean } }) => {
    if (!permissions.some((p) => context.can(p))) throw redirect({ to: '/app' });
  };
}
