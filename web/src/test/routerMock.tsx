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
    useRouter: () => ({ invalidate: routerMock.invalidate }),
    redirect: fakeRedirect,
    Outlet: () => <div data-testid="outlet" />,
    Link: ({
      to,
      children,
      onClick,
    }: {
      to: string;
      children: ReactNode;
      onClick?: () => void;
    }) => (
      <a href={to} onClick={onClick}>
        {children}
      </a>
    ),
  };
}

/** Stand-in for `redirect` returning a plain marker object. */
export function fakeRedirect(opts: unknown) {
  return { redirect: opts };
}
