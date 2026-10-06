import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import type { Grant } from '../../api/authzTypes';
import { apiKey, catalog, sites } from '../../test/fixtures';
import { renderWithI18n } from '../../test/render';
import { ApiKeyTable, keyState } from './ApiKeyTable';
import { GrantsEditor } from './GrantsEditor';
import { groupByService } from './queries';

describe('groupByService', () => {
  it('keeps the catalogue order within each service', () => {
    expect(groupByService(catalog).map(([s, p]) => [s, p.map((x) => x.name)])).toEqual([
      ['members', ['members.member.read', 'members.member.read_private']],
      ['authz', ['authz.apikey.read']],
      ['inventory', ['inventory.item.read']],
    ]);
  });
});

describe('keyState', () => {
  it('derives the lifecycle state', () => {
    const now = Date.parse('2026-06-01T00:00:00Z');
    expect(keyState(apiKey(), now)).toBe('active');
    expect(keyState(apiKey({ expires_at: '2026-07-01T00:00:00Z' }), now)).toBe('active');
    expect(keyState(apiKey({ expires_at: '2026-05-01T00:00:00Z' }), now)).toBe('expired');
    expect(keyState(apiKey({ revoked_at: '2026-05-01T00:00:00Z' }), now)).toBe('revoked');
  });
});

describe('ApiKeyTable', () => {
  it('renders keys and actions only for active ones', () => {
    renderWithI18n(
      <ApiKeyTable
        keys={[
          apiKey({ expires_at: '2099-01-01T00:00:00Z' }),
          apiKey({ id: 'k2', name: 'Expired', expires_at: '2000-01-01T00:00:00Z' }),
        ]}
        actions={(k) => <button type="button">act {k.id}</button>}
      />,
    );
    expect(screen.getAllByText('atl_abcd1234_…', { exact: false })).toHaveLength(2);
    expect(screen.getAllByText('Aucune')).toHaveLength(2);
    expect(screen.getAllByText('Toutes')).toHaveLength(2);
    expect(screen.getByText('Expirée')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'act k1' })).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'act k2' })).not.toBeInTheDocument();
    expect(screen.queryByText('Propriétaire')).not.toBeInTheDocument();
  });

  it('shows an empty state', () => {
    renderWithI18n(<ApiKeyTable keys={[]} />);
    expect(screen.getByText("Aucune clé d'API.")).toBeInTheDocument();
  });
});

describe('GrantsEditor', () => {
  const grants: Grant[] = [
    { permission: 'members.member.read_private', resource: 'atl:members:paris:member/*' },
    { permission: 'custom.thing.read', resource: 'weird' },
  ];

  it('renders read-only grants with flags, unknown services and server errors', () => {
    renderWithI18n(
      <GrantsEditor
        value={grants}
        onChange={vi.fn()}
        permissions={catalog}
        sites={sites}
        errors={{ 'grants.1': 'unknown_permission' }}
        readOnly
      />,
    );
    expect(screen.getByText('Sensible')).toBeInTheDocument();
    expect(screen.getByText(/site paris/)).toBeInTheDocument();
    expect(screen.getByText(/ressource weird/)).toBeInTheDocument();
    expect(screen.getByText('custom')).toBeInTheDocument();
    expect(screen.getByText(/Permission inconnue/)).toBeInTheDocument();
    expect(screen.queryByRole('button')).not.toBeInTheDocument();
  });

  it('adds a resource grant on any site and ignores duplicates', async () => {
    const user = userEvent.setup();
    const onChange = vi.fn();
    const existing: Grant = {
      permission: 'inventory.item.read',
      resource: 'atl:inventory:*:item/*',
    };
    renderWithI18n(
      <GrantsEditor value={[existing]} onChange={onChange} permissions={catalog} sites={sites} />,
    );
    await user.selectOptions(screen.getByLabelText('Permission'), 'inventory.item.read');
    await user.click(screen.getByRole('button', { name: 'Ajouter' }));
    expect(onChange).not.toHaveBeenCalled();

    await user.selectOptions(screen.getByLabelText('Permission'), 'inventory.item.read');
    await user.selectOptions(screen.getByLabelText('Portée'), 'resource');
    expect(screen.getByRole('option', { name: 'Tous les sites' })).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Ajouter' }));
    expect(screen.getByRole('alert')).toHaveTextContent('Ressource invalide');
    await user.type(screen.getByLabelText('Identifiant de la ressource'), ' drill ');
    await user.click(screen.getByRole('button', { name: 'Ajouter' }));
    expect(onChange).toHaveBeenCalledWith([
      existing,
      { permission: 'inventory.item.read', resource: 'atl:inventory:*:item/drill' },
    ]);
  });
});
