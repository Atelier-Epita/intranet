import {
  createMemoryHistory,
  createRootRoute,
  createRoute,
  createRouter,
  RouterProvider,
} from '@tanstack/react-router';
import type { ReactElement } from 'react';
import { type AppRenderOptions, renderApp } from './app';

/**
 * Renders `ui` inside a real TanStack router (memory history) at `url`, with the `renderApp`
 * providers. Use it for components reading or writing the URL (route modals, filters…);
 * rendering is async, so query with `findBy*`. Do not combine with the router module mock.
 */
export function renderWithRouter(
  ui: ReactElement,
  { url = '/', ...options }: AppRenderOptions & { url?: string } = {},
) {
  const history = createMemoryHistory({ initialEntries: [url] });
  const rootRoute = createRootRoute();
  const anyRoute = createRoute({ getParentRoute: () => rootRoute, path: '$', component: () => ui });
  const indexRoute = createRoute({
    getParentRoute: () => rootRoute,
    path: '/',
    component: () => ui,
  });
  const router = createRouter({
    routeTree: rootRoute.addChildren([indexRoute, anyRoute]),
    history,
  });
  const result = renderApp(<RouterProvider router={router} />, options);
  return { ...result, router, history };
}

/** Current search string of a router rendered by `renderWithRouter` (e.g. `?modal=x`). */
export function currentSearch(router: ReturnType<typeof renderWithRouter>['router']): string {
  return router.state.location.searchStr;
}
