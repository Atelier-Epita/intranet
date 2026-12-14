import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { isAdminMode, setAdminMode } from '../../api/adminMode';
import type { AuditRecord } from '../../api/authzTypes';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page, problem } from '../../test/app';
import { typeDate } from '../../test/fields';
import { apiKey } from '../../test/fixtures';
import { currentSearch, renderWithRouter } from '../../test/router';
import { AllApiKeysPage } from './AllApiKeysPage';
import { AuditPage, rangeToIso } from './AuditPage';

afterEach(() => {
  vi.unstubAllGlobals();
  setAdminMode(false);
});

const record: AuditRecord = {
  id: 'a1',
  time: '2026-03-01T10:00:00Z',
  service: 'members',
  action: 'members.member.read_private',
  resource: 'atl:members:*:member/m1',
  outcome: 'denied',
  actor_kind: 'user',
  actor_id: 'kc-1',
  admin_mode: true,
};

function renderAudit(url = '/app/admin/audit-log') {
  return renderWithRouter(<AuditPage />, { url, permissions: [Permissions.auditRead] });
}

describe('AuditPage', () => {
  it('converts a day range to instants', () => {
    expect(rangeToIso(null)).toEqual({});
    const { from, to } = rangeToIso({ start: '2026-01-01', end: '2026-01-02' });
    expect(Date.parse(to ?? '') - Date.parse(from ?? '')).toBe(2 * 86_400_000);
  });

  it('lists records and applies filters to the query', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      'GET /v1/audit/records': page([
        record,
        { ...record, id: 'a2', outcome: 'success', resource: undefined, actor_kind: 'service' },
      ]),
      'GET /v1/members/directory': page([{ id: 'kc-1', display_name: 'Ada Lovelace' }]),
    });
    renderAudit();
    const table = await screen.findByRole('grid', { name: "Journal d'audit" });
    expect(await within(table).findByText('Refusé')).toBeInTheDocument();
    expect(within(table).getAllByText('Mode admin').length).toBeGreaterThan(0);
    expect(within(table).getByText('Service')).toBeInTheDocument();
    await user.click(screen.getByRole('combobox', { name: 'Acteur' }));
    await user.click(await screen.findByRole('option', { name: /Ada Lovelace/ }));
    await user.type(screen.getByRole('textbox', { name: 'Action' }), 'members');
    await typeDate(user, /Période/, '2026-01-01');
    await waitFor(() => {
      const q = api.find('GET /v1/audit/records').at(-1)?.query;
      expect([q?.get('actor_id'), q?.get('action')]).toEqual(['kc-1', 'members']);
    });
    await user.click(screen.getByRole('button', { name: 'Réinitialiser les filtres' }));
    await waitFor(() =>
      expect(api.find('GET /v1/audit/records').at(-1)?.query.has('actor_id')).toBe(false),
    );
  });

  it('shows a verified record in a modal', async () => {
    const user = userEvent.setup();
    mockApi({
      'GET /v1/audit/records': page([record]),
      'GET /v1/audit/records/a1': { ...record, verified: true, refs: { member: 'm1' } },
    });
    const { router } = renderAudit();
    await user.click(await screen.findByText('members.member.read_private'));
    const dialog = await screen.findByRole('dialog', { name: "Enregistrement d'audit" });
    expect(currentSearch(router)).toBe('?modal=audit-record&id=a1');
    expect(await within(dialog).findByText('Vérifié')).toBeInTheDocument();
    expect(within(dialog).getByText('member')).toBeInTheDocument();
    expect(within(dialog).getByText('members')).toBeInTheDocument();
  });

  it('flags records failing verification and unverified ones', async () => {
    let tampered = true;
    mockApi({
      'GET /v1/audit/records': page([record]),
      'GET /v1/audit/records/a1': () =>
        tampered ? problem(409, 'audit_verification_failed') : { ...record, verified: false },
    });
    const { unmount } = renderAudit('/app/admin/audit-log?modal=audit-record&id=a1');
    expect(await screen.findByText(/ne correspond pas/)).toBeInTheDocument();
    unmount();
    tampered = false;
    renderAudit('/app/admin/audit-log?modal=audit-record&id=a1');
    const dialog = await screen.findByRole('dialog', { name: "Enregistrement d'audit" });
    expect(await within(dialog).findByText('Non vérifié')).toBeInTheDocument();
  });

  it('offers a step-up', async () => {
    mockApi({ 'GET /v1/audit/records': () => problem(403, 'step_up_required') });
    renderAudit();
    expect(await screen.findByRole('button', { name: 'Valider mon identité' })).toHaveAttribute(
      'aria-haspopup',
      'dialog',
    );
  });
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
    renderWithRouter(<AllApiKeysPage />, { permissions: [Permissions.apiKeysRead] });
    expect(
      await screen.findByText('Cette action nécessite le mode administrateur.'),
    ).toBeInTheDocument();
    expect(api.calls).toHaveLength(0);
    await user.click(screen.getByRole('button', { name: 'Activer le mode administrateur' }));
    expect(isAdminMode()).toBe(true);
    expect(await screen.findByText('CI')).toBeInTheDocument();
  });

  it('hides the admin mode button when the user cannot enable it', async () => {
    mockApi({});
    renderWithRouter(<AllApiKeysPage />, { me: { can_admin_mode: false } });
    await screen.findByText('Cette action nécessite le mode administrateur.');
    expect(screen.queryByRole('button', { name: 'Activer le mode administrateur' })).toBeNull();
  });

  it('lists every key with owners, filters and revokes active ones', async () => {
    const user = userEvent.setup();
    setAdminMode(true);
    const api = mockApi({
      'GET /v1/authz/api-keys': page(keys),
      'GET /v1/projects': page([{ id: 'p1', name: 'Atelier' }]),
      'DELETE /v1/authz/api-keys/k1': noContent(),
    });
    renderWithRouter(<AllApiKeysPage />, {
      permissions: [Permissions.apiKeysRead, Permissions.apiKeysRevoke],
    });
    const table = await screen.findByRole('grid', { name: "Mes clés d'API" });
    expect(await within(table).findByText('Révoquée')).toBeInTheDocument();
    expect(within(table).getByText('p1')).toBeInTheDocument();
    expect(within(table).getAllByRole('button', { name: 'Actions' })).toHaveLength(1);
    await user.click(screen.getByRole('button', { name: /Type de propriétaire/ }));
    await user.click(await screen.findByRole('option', { name: 'Projet' }));
    await user.click(screen.getByRole('combobox', { name: 'Identifiant du propriétaire' }));
    await user.click(await screen.findByRole('option', { name: /Atelier/ }));
    await waitFor(() => {
      const q = api.find('GET /v1/authz/api-keys').at(-1)?.query;
      expect([q?.get('owner_kind'), q?.get('owner_id')]).toEqual(['project', 'p1']);
    });
    await user.click(within(table).getByRole('button', { name: 'Actions' }));
    await user.click(await screen.findByRole('menuitem', { name: 'Révoquer' }));
    await user.click(
      within(await screen.findByRole('dialog', { name: 'Révoquer' })).getByRole('button', {
        name: 'Révoquer',
      }),
    );
    await waitFor(() => expect(api.find('DELETE /v1/authz/api-keys/k1')).toHaveLength(1));
  });

  it('has no revoke action without the permission', async () => {
    setAdminMode(true);
    mockApi({ 'GET /v1/authz/api-keys': page(keys) });
    renderWithRouter(<AllApiKeysPage />, { permissions: [Permissions.apiKeysRead] });
    expect(await screen.findByText('CI')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Actions' })).toBeNull();
  });
});
