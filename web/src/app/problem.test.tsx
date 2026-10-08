import type { UseQueryResult } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { isAdminMode, setAdminMode } from '../api/adminMode';
import { ApiError } from '../api/client';
import { PrefsProvider } from '../components/PrefsProvider';
import { Permissions } from '../lib/permissions';
import { renderApp, testMe } from '../test/app';
import { routerMock } from '../test/routerMock';
import { guardAny } from './guard';
import { visibleNavItems } from './nav';
import { ProblemAlert } from './ProblemAlert';
import { QueryState } from './QueryState';
import { useSession } from './SessionContext';
import { UserMenu } from './UserMenu';

vi.mock('@tanstack/react-router', async () =>
  (await import('../test/routerMock')).mockRouterModule(),
);

afterEach(() => {
  setAdminMode(false);
  routerMock.invalidate.mockClear();
  window.history.replaceState(null, '', '/');
});

function apiError(status: number, code?: string) {
  return new ApiError({ type: 'about:blank', title: 't', status, code });
}

describe('ProblemAlert', () => {
  it('offers a passkey step-up back to the current page', () => {
    window.history.replaceState(null, '', '/app/members/m1?tab=profile');
    const onRetry = vi.fn();
    renderApp(<ProblemAlert error={apiError(403, 'step_up_required')} onRetry={onRetry} />);
    const link = screen.getByRole('link', { name: "Valider avec une clé d'accès" });
    expect(link).toHaveAttribute(
      'href',
      'http://localhost:8080/v1/auth/step-up?redirect=%2Fapp%2Fmembers%2Fm1%3Ftab%3Dprofile',
    );
    expect(screen.queryByRole('button', { name: 'Réessayer' })).toBeNull();
  });

  it('enables admin mode when allowed', async () => {
    renderApp(<ProblemAlert error={apiError(403, 'admin_mode_required')} />);
    expect(screen.getByRole('alert')).toHaveTextContent('nécessite le mode administrateur');
    await userEvent.click(screen.getByRole('button', { name: 'Activer le mode administrateur' }));
    expect(isAdminMode()).toBe(true);
    expect(routerMock.invalidate).toHaveBeenCalled();
  });

  it('hides the admin mode action from users who cannot use it', () => {
    renderApp(<ProblemAlert error={apiError(403, 'admin_mode_required')} />, {
      me: { can_admin_mode: false },
    });
    expect(screen.queryByRole('button')).toBeNull();
  });

  it.each([
    [apiError(403), "Vous n'avez pas la permission"],
    [apiError(404), 'Élément introuvable'],
    [apiError(409), 'en conflit'],
    [apiError(422), 'Certains champs sont invalides'],
    [apiError(429), 'Trop de requêtes'],
    [apiError(500), "L'opération a échoué"],
    [apiError(409, 'status_in_use'), 'encore utilisé'],
    [new Error('boom'), "L'opération a échoué"],
  ])('maps errors to messages (%#)', async (error, text) => {
    const onRetry = vi.fn();
    renderApp(<ProblemAlert error={error} onRetry={onRetry} />);
    expect(screen.getByRole('alert')).toHaveTextContent(text);
    await userEvent.click(screen.getByRole('button', { name: 'Réessayer' }));
    expect(onRetry).toHaveBeenCalled();
  });

  it('renders in English', () => {
    renderApp(<ProblemAlert error={apiError(0, 'network_error')} />, { lang: 'en' });
    expect(screen.getByRole('alert')).toHaveTextContent('The server cannot be reached');
  });
});

describe('QueryState', () => {
  const base = { refetch: vi.fn() } as unknown as UseQueryResult<string>;

  it('renders loading, error and data states', async () => {
    const { unmount } = renderApp(
      <QueryState query={{ ...base, isPending: true } as UseQueryResult<string>}>
        {(d) => <p>{d}</p>}
      </QueryState>,
    );
    expect(screen.getByRole('status')).toHaveAttribute('aria-busy', 'true');
    unmount();
    renderApp(
      <QueryState
        query={
          {
            ...base,
            isPending: false,
            isError: true,
            error: apiError(500),
          } as UseQueryResult<string>
        }
      >
        {(d) => <p>{d}</p>}
      </QueryState>,
    );
    await userEvent.click(screen.getByRole('button', { name: 'Réessayer' }));
    expect(base.refetch).toHaveBeenCalled();
  });

  it('renders the data', () => {
    renderApp(
      <QueryState
        query={{ ...base, isPending: false, isError: false, data: 'ok' } as UseQueryResult<string>}
      >
        {(d) => <p>{d}</p>}
      </QueryState>,
    );
    expect(screen.getByText('ok')).toBeInTheDocument();
  });
});

describe('session, guards and navigation', () => {
  it('throws outside the provider', () => {
    function Probe() {
      useSession();
      return null;
    }
    vi.spyOn(console, 'error').mockImplementation(() => {});
    expect(() => render(<Probe />)).toThrow('useSession must be used inside SessionProvider');
    vi.restoreAllMocks();
  });

  it('guardAny redirects unless one permission is held', () => {
    const guard = guardAny([Permissions.rolesRead, Permissions.auditRead]);
    const can = (p?: string) => p === Permissions.auditRead;
    expect(() => guard({ context: { can } })).not.toThrow();
    expect(() => guard({ context: { can: () => false } })).toThrow();
  });

  it('shows administration when any admin permission is held', () => {
    const keys = (perms: string[]) =>
      visibleNavItems((p) => !p || perms.includes(p)).map((i) => i.key);
    expect(keys([])).not.toContain('admin');
    expect(keys([Permissions.statusesManage])).toContain('admin');
  });

  it('links the profile from the user menu', async () => {
    renderApp(
      <PrefsProvider initialTheme="light">
        <UserMenu me={testMe} />
      </PrefsProvider>,
    );
    await userEvent.click(screen.getByRole('button', { name: /Menu utilisateur/ }));
    expect(screen.getByRole('link', { name: 'Mon profil' })).toHaveAttribute(
      'href',
      '/app/profile',
    );
  });
});
