import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { renderWithRouter } from '../../test/router';
import { AdminHeader, AdminHome } from './AdminLayout';
import { parseAdminSearch } from './overlays';
import { ADMIN_PERMISSIONS, visibleSections } from './sections';

describe('admin sections', () => {
  it('lists only sections allowed by a permission', () => {
    const can = (p?: string) => p === Permissions.auditRead || p === Permissions.sitesManage;
    expect(visibleSections(can).map((s) => s.key)).toEqual(['organization', 'audit']);
    expect(ADMIN_PERMISSIONS).toContain(Permissions.rolesRead);
    expect(new Set(ADMIN_PERMISSIONS).size).toBe(ADMIN_PERMISSIONS.length);
    expect(parseAdminSearch({ panel: 'role', id: 'r1', modal: '', x: 1 })).toEqual({
      panel: 'role',
      id: 'r1',
      tab: undefined,
      modal: undefined,
      item: undefined,
    });
  });

  it('hub shows one card per visible section', async () => {
    renderWithRouter(<AdminHome />, {
      url: '/app/admin',
      permissions: [Permissions.statusesManage, Permissions.rolesRead],
    });
    expect(await screen.findByRole('heading', { name: 'Administration' })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: /Statuts/ })).toHaveAttribute(
      'href',
      '/app/admin/statuses',
    );
    expect(screen.getByRole('link', { name: /Rôles/ })).toBeInTheDocument();
    expect(screen.queryByRole('link', { name: /Journal d'audit/ })).toBeNull();
    expect(screen.getByText("Statuts d'adhésion personnalisables.")).toBeInTheDocument();
  });

  it('section header links back to the hub', async () => {
    renderWithRouter(<AdminHeader section="audit" />, { url: '/app/admin/audit-log' });
    expect(await screen.findByRole('heading', { name: "Journal d'audit" })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Administration' })).toHaveAttribute(
      'href',
      '/app/admin',
    );
  });
});
