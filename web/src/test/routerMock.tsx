import type { ReactNode } from 'react';
import { vi } from 'vitest';

/** Spies shared by the `@tanstack/react-router` mock used in component tests. */
export const routerMock = {
  navigate: vi.fn(async (_opts: unknown) => {}),
  invalidate: vi.fn(async () => {}),
};

export function mockRouterModule() {
  return {
    useNavigate: () => routerMock.navigate,
    useRouterState: ({ select }: { select: (state: unknown) => unknown }) =>
      select({ location: { pathname: '/app', search: {} } }),
    useRouter: () => ({ invalidate: routerMock.invalidate }),
    redirect: fakeRedirect,
    Outlet: () => <div data-testid="outlet" />,
    Link: ({
      to,
      children,
      onClick,
      'aria-current': current,
    }: {
      to: string;
      children: ReactNode;
      onClick?: () => void;
      'aria-current'?: 'page';
    }) => (
      <a href={to} onClick={onClick} aria-current={current}>
        {children}
      </a>
    ),
  };
}

/** Stand-in for `redirect` returning a plain marker object. */
export function fakeRedirect(opts: unknown) {
  return { redirect: opts };
}
