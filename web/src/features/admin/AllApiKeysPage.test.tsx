import { configure, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { isAdminMode, setAdminMode } from '../../api/adminMode';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page, renderApp } from '../../test/app';
import { apiKey } from '../../test/fixtures';
import { AllApiKeysPage } from './AllApiKeysPage';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

configure({ asyncUtilTimeout: 3000 });
afterEach(() => {
  vi.unstubAllGlobals();
  setAdminMode(false);
});

const keys = [
  apiKey({
    grants: [{ permission: 'inventory.item.read', resource: 'atl:inventory:*:item/*' }],
    allowed_cidrs: ['192.0.2.0/24'],
    last_used_at: '2026-01-02T10:00:00Z',
  }),
  apiKey({
    id: 'k2',
    name: 'Old',
    owner_kind: 'project',
    owner_id: 'p1',
    revoked_at: '2026-01-01T00:00:00Z',
  }),
];

describe('AllApiKeysPage', () => {
  it('asks for admin mode before listing', async () => {
    const user = userEvent.setup();
    const api = mockApi({ 'GET /v1/authz/api-keys': page(keys) });
    renderApp(<AllApiKeysPage />, { permissions: [Permissions.apiKeysRead] });
    expect(screen.getByText('Cette action nécessite le mode administrateur.')).toBeInTheDocument();
    expect(api.calls).toHaveLength(0);
    await user.click(screen.getByRole('button', { name: 'Activer le mode administrateur' }));
    expect(isAdminMode()).toBe(true);
    expect(await screen.findByText('CI')).toBeInTheDocument();
  });

  it('hides the admin mode button when the user cannot enable it', () => {
    mockApi({});
    renderApp(<AllApiKeysPage />, { me: { can_admin_mode: false } });
    expect(screen.queryByRole('button', { name: 'Activer le mode administrateur' })).toBeNull();
  });

  it('lists every key with the admin header, filters and revokes', async () => {
    const user = userEvent.setup();
    setAdminMode(true);
    const api = mockApi({
      'GET /v1/authz/api-keys': page(keys),
      'DELETE /v1/authz/api-keys/k1': noContent(),
    });
    renderApp(<AllApiKeysPage />, {
      permissions: [Permissions.apiKeysRead, Permissions.apiKeysRevoke],
    });
    expect(await screen.findByText('CI')).toBeInTheDocument();
    const init = api.fn.mock.calls[0]?.[1] as RequestInit;
    expect((init.headers as Record<string, string>)['X-Atl-Admin-Mode']).toBe('1');
    expect(screen.getByText('192.0.2.0/24')).toBeInTheDocument();
    expect(screen.getByText('Révoquée')).toBeInTheDocument();
    expect(screen.getByText('p1')).toBeInTheDocument();
    expect(screen.getAllByRole('button', { name: 'Révoquer' })).toHaveLength(1);

    await user.selectOptions(screen.getByLabelText('Type de propriétaire'), 'project');
    await user.type(screen.getByLabelText('Identifiant du propriétaire'), 'p1');
    await vi.waitFor(() => {
      const last = api.find('GET /v1/authz/api-keys').at(-1);
      expect(last?.query.get('owner_kind')).toBe('project');
      expect(last?.query.get('owner_id')).toBe('p1');
    });

    await user.click(screen.getByRole('button', { name: 'Révoquer' }));
    await user.click(screen.getByRole('button', { name: 'Confirmer : Révoquer' }));
    await vi.waitFor(() => expect(api.find('DELETE /v1/authz/api-keys/k1')).toHaveLength(1));
  });

  it('has no revoke action without the permission', async () => {
    setAdminMode(true);
    mockApi({ 'GET /v1/authz/api-keys': page([]) });
    renderApp(<AllApiKeysPage />, { permissions: [Permissions.apiKeysRead] });
    expect(await screen.findByText("Aucune clé d'API.")).toBeInTheDocument();
  });
});
