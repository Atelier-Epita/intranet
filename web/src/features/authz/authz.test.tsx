import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import type { Grant } from '../../api/authzTypes';
import { renderApp } from '../../test/app';
import { apiKey, catalog, sites } from '../../test/fixtures';
import { ApiKeysTable } from './ApiKeysTable';
import { keyState, parseCidrs } from './apiKeys';
import { GrantsEditor } from './GrantsEditor';
import { groupByService } from './queries';

describe('authz helpers', () => {
  it('groups permissions by service in catalogue order', () => {
    expect(groupByService(catalog).map(([s, p]) => [s, p.map((x) => x.name)])).toEqual([
      ['members', ['members.member.read', 'members.member.read_private']],
      ['authz', ['authz.apikey.read']],
      ['inventory', ['inventory.item.read']],
    ]);
  });

  it('derives the key lifecycle state', () => {
    const now = Date.parse('2026-06-01T00:00:00Z');
    expect(keyState(apiKey(), now)).toBe('active');
    expect(keyState(apiKey({ expires_at: '2026-07-01T00:00:00Z' }), now)).toBe('active');
    expect(keyState(apiKey({ expires_at: '2026-05-01T00:00:00Z' }), now)).toBe('expired');
    expect(keyState(apiKey({ revoked_at: '2026-05-01T00:00:00Z' }), now)).toBe('revoked');
  });

  it('parses CIDR allow-lists', () => {
    expect(parseCidrs(' 192.0.2.0/24,\n2001:db8::/32\n')).toEqual({
      cidrs: ['192.0.2.0/24', '2001:db8::/32'],
    });
    expect(parseCidrs('nope').error).toBe('invalid_cidr');
    expect(parseCidrs(Array(51).fill('10.0.0.0/8').join('\n')).error).toBe('max');
  });
});

describe('ApiKeysTable', () => {
  it('renders keys, states and actions for active keys only', async () => {
    const user = userEvent.setup();
    const onAction = vi.fn();
    renderApp(
      <ApiKeysTable
        showOwner
        rows={[
          apiKey({ expires_at: '2099-01-01T00:00:00Z' }),
          apiKey({ id: 'k2', name: 'Expired', expires_at: '2000-01-01T00:00:00Z' }),
        ]}
        rowActions={() => [{ id: 'x', label: 'Act', onAction }]}
      />,
    );
    expect(screen.getAllByText('atl_abcd1234_…')).toHaveLength(2);
    expect(screen.getAllByText('Aucune')).toHaveLength(2);
    expect(screen.getAllByText('Toutes')).toHaveLength(2);
    expect(screen.getByText('Expirée')).toBeInTheDocument();
    const menus = screen.getAllByRole('button', { name: 'Actions' });
    expect(menus).toHaveLength(1);
    await user.click(menus[0] as HTMLElement);
    await user.click(await screen.findByRole('menuitem', { name: 'Act' }));
    expect(onAction).toHaveBeenCalled();
  });

  it('shows an empty state', () => {
    renderApp(<ApiKeysTable rows={[]} />);
    expect(screen.getByText("Aucune clé d'API.")).toBeInTheDocument();
  });
});

describe('GrantsEditor', () => {
  const grants: Grant[] = [
    { permission: 'members.member.read_private', resource: 'atl:members:paris:member/*' },
    { permission: 'authz.apikey.read', resource: 'atl:authz:*:apikey/*' },
    { permission: 'custom.thing.read', resource: 'weird' },
  ];

  it('renders read-only grants with flags, unknown services and server errors', () => {
    renderApp(
      <GrantsEditor
        value={grants}
        onChange={vi.fn()}
        permissions={catalog}
        sites={sites}
        errors={{ 'grants.2': 'unknown_permission' }}
        readOnly
      />,
    );
    expect(screen.getByText('Sensible')).toBeInTheDocument();
    expect(screen.getByText('Mode admin')).toBeInTheDocument();
    expect(screen.getByText('site Paris')).toBeInTheDocument();
    expect(screen.getByText('ressource weird')).toBeInTheDocument();
    expect(screen.getByRole('region', { name: 'custom' })).toBeInTheDocument();
    expect(screen.getByRole('region', { name: 'Membres' })).toBeInTheDocument();
    expect(screen.getByText('Permission inconnue.')).toBeInTheDocument();
    expect(screen.queryByRole('button')).not.toBeInTheDocument();
  });

  it('adds a resource grant on any site and ignores duplicates', async () => {
    const user = userEvent.setup();
    const onChange = vi.fn();
    const existing: Grant = {
      permission: 'inventory.item.read',
      resource: 'atl:inventory:*:item/*',
    };
    renderApp(
      <GrantsEditor value={[existing]} onChange={onChange} permissions={catalog} sites={sites} />,
    );
    await user.click(screen.getByRole('button', { name: 'Ajouter une permission' }));
    let dialog = await screen.findByRole('dialog', { name: 'Ajouter une permission' });
    await user.click(within(dialog).getByRole('checkbox', { name: 'inventory.item.read' }));
    await user.click(within(dialog).getByRole('button', { name: 'Ajouter' }));
    expect(onChange).not.toHaveBeenCalled();

    await user.click(screen.getByRole('button', { name: 'Ajouter une permission' }));
    dialog = await screen.findByRole('dialog', { name: 'Ajouter une permission' });
    await user.click(within(dialog).getByRole('checkbox', { name: 'inventory.item.read' }));
    await user.click(within(dialog).getByRole('button', { name: /Portée/ }));
    await user.click(await screen.findByRole('option', { name: 'Une ressource' }));
    expect(within(dialog).getByRole('button', { name: /Tous les sites/ })).toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', { name: 'Ajouter' }));
    expect(within(dialog).getByText('Ressource invalide pour cette permission.')).toBeVisible();
    await user.type(
      within(dialog).getByRole('textbox', { name: /Identifiant de la ressource/ }),
      ' drill ',
    );
    await user.click(within(dialog).getByRole('button', { name: 'Ajouter' }));
    expect(onChange).toHaveBeenCalledWith([
      existing,
      { permission: 'inventory.item.read', resource: 'atl:inventory:*:item/drill' },
    ]);
  });

  it('adds a shift-clicked range of permissions at once', async () => {
    const user = userEvent.setup();
    const onChange = vi.fn();
    renderApp(<GrantsEditor value={[]} onChange={onChange} permissions={catalog} sites={sites} />);
    await user.click(screen.getByRole('button', { name: 'Ajouter une permission' }));
    const dialog = await screen.findByRole('dialog', { name: 'Ajouter une permission' });
    await user.click(within(dialog).getByRole('checkbox', { name: 'members.member.read' }));
    await user.keyboard('{Shift>}');
    await user.click(within(dialog).getByRole('checkbox', { name: 'authz.apikey.read' }));
    await user.keyboard('{/Shift}');
    await user.click(within(dialog).getByRole('button', { name: 'Ajouter' }));
    expect(onChange).toHaveBeenCalledWith([
      { permission: 'members.member.read', resource: 'atl:members:*:member/*' },
      { permission: 'members.member.read_private', resource: 'atl:members:*:member/*' },
      { permission: 'authz.apikey.read', resource: 'atl:authz:*:apikey/*' },
    ]);
  });

  it('removes a shift-clicked range of grants at once', async () => {
    const user = userEvent.setup();
    const onChange = vi.fn();
    renderApp(
      <GrantsEditor value={grants} onChange={onChange} permissions={catalog} sites={sites} />,
    );
    await user.click(screen.getByRole('checkbox', { name: 'authz.apikey.read' }));
    await user.keyboard('{Shift>}');
    await user.click(screen.getByRole('checkbox', { name: 'custom.thing.read' }));
    await user.keyboard('{/Shift}');
    await user.click(screen.getByRole('button', { name: 'Retirer la sélection (2)' }));
    expect(onChange).toHaveBeenCalledWith([grants[0]]);
  });

  it('grants wildcards, which cover their permissions and exclude a single resource', async () => {
    const user = userEvent.setup();
    const onChange = vi.fn();
    renderApp(
      <GrantsEditor value={[]} onChange={onChange} permissions={catalog} sites={sites} wildcards />,
    );
    await user.click(screen.getByRole('button', { name: 'Ajouter une permission' }));
    const dialog = await screen.findByRole('dialog', { name: 'Ajouter une permission' });
    const box = (name: string) => within(dialog).getByRole('checkbox', { name });
    await user.click(box('members.member.read'));
    await user.click(box('inventory.item.read'));
    await user.click(box('Tout : Membres'));
    expect(box('members.member.read_private')).toBeChecked();
    expect(box('members.member.read_private')).toBeDisabled();
    expect(within(dialog).getByText(/prochaines versions/)).toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', { name: /Portée/ }));
    expect(await screen.findByRole('option', { name: 'Un site' })).toBeInTheDocument();
    expect(screen.queryByRole('option', { name: 'Une ressource' })).not.toBeInTheDocument();
    await user.keyboard('{Escape}');
    await user.click(within(dialog).getByRole('button', { name: 'Ajouter' }));
    expect(onChange).toHaveBeenCalledWith([
      { permission: 'members.*', resource: 'atl:members:*:*/*' },
      { permission: 'inventory.item.read', resource: 'atl:inventory:*:item/*' },
    ]);
  });

  it('replaces every choice by all permissions and shows them as sensitive', async () => {
    const user = userEvent.setup();
    const onChange = vi.fn();
    const all: Grant = { permission: '*', resource: 'atl:*:*:*/*' };
    const { unmount } = renderApp(
      <GrantsEditor value={[]} onChange={onChange} permissions={catalog} sites={sites} wildcards />,
    );
    await user.click(screen.getByRole('button', { name: 'Ajouter une permission' }));
    const dialog = await screen.findByRole('dialog', { name: 'Ajouter une permission' });
    await user.click(within(dialog).getByRole('checkbox', { name: 'Tout : Membres' }));
    await user.click(within(dialog).getByRole('checkbox', { name: 'Toutes les permissions' }));
    await user.click(within(dialog).getByRole('button', { name: 'Ajouter' }));
    expect(onChange).toHaveBeenCalledWith([all]);
    unmount();

    renderApp(
      <GrantsEditor
        value={[all]}
        onChange={vi.fn()}
        permissions={catalog}
        sites={sites}
        readOnly
      />,
    );
    expect(screen.getByRole('region', { name: 'Toutes les permissions' })).toBeInTheDocument();
    expect(screen.getByText('Sensible')).toBeInTheDocument();
    expect(screen.getByText('Mode admin')).toBeInTheDocument();
    expect(screen.getByText("Toute l'organisation")).toBeInTheDocument();
  });
});
