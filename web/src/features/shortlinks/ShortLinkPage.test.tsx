import { screen, waitFor } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { mockApi, problem, renderApp } from '../../test/app';
import { routerMock } from '../../test/routerMock';
import { ShortLinkPage } from './ShortLinkPage';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

afterEach(() => {
  vi.unstubAllGlobals();
  routerMock.navigate.mockClear();
});

const link = (path: string) => ({
  id: 'aZ3_k9',
  path,
  url: 'https://intra.test/s/aZ3_k9',
  created_at: '2026-12-21T10:00:00Z',
  expires_at: '2027-06-19T10:00:00Z',
});

describe('ShortLinkPage', () => {
  it('opens the shared page in place of the short link', async () => {
    mockApi({ 'GET /v1/shortlinks/aZ3_k9': link('/app/members/01J?tab=history#t') });
    renderApp(<ShortLinkPage id="aZ3_k9" />);
    await waitFor(() =>
      expect(routerMock.navigate).toHaveBeenCalledWith({
        href: '/app/members/01J?tab=history#t',
        replace: true,
      }),
    );
    expect(screen.getByRole('status')).toHaveTextContent('Ouverture de la page partagée…');
  });

  it('never leaves the intranet', async () => {
    mockApi({ 'GET /v1/shortlinks/aZ3_k9': link('//evil.test/app') });
    renderApp(<ShortLinkPage id="aZ3_k9" />);
    await waitFor(() =>
      expect(routerMock.navigate).toHaveBeenCalledWith({ href: '/app', replace: true }),
    );
  });

  it('explains an unknown or expired link', async () => {
    mockApi({});
    renderApp(<ShortLinkPage id="gone00" />);
    expect(await screen.findByText("Ce lien n'existe pas ou a expiré")).toBeInTheDocument();
    expect(routerMock.navigate).not.toHaveBeenCalled();
  });

  it('offers a retry on other errors', async () => {
    mockApi({ 'GET /v1/shortlinks/aZ3_k9': () => problem(503, 'unavailable') });
    renderApp(<ShortLinkPage id="aZ3_k9" />);
    expect(await screen.findByRole('alert')).toBeInTheDocument();
  });
});
