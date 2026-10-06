import { screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { renderApp } from '../../test/app';
import { AdminHome, AdminLayout } from './AdminLayout';
import { ADMIN_PERMISSIONS, visibleSections } from './sections';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

describe('admin sections', () => {
  it('lists only sections allowed by a permission', () => {
    const can = (p?: string) => p === Permissions.auditRead || p === Permissions.sitesManage;
    expect(visibleSections(can).map((s) => s.key)).toEqual(['organization', 'audit']);
    expect(ADMIN_PERMISSIONS).toContain(Permissions.rolesRead);
    expect(new Set(ADMIN_PERMISSIONS).size).toBe(ADMIN_PERMISSIONS.length);
  });

  it('renders the menu and the outlet', () => {
    renderApp(<AdminLayout />, { permissions: [Permissions.rolesRead] });
    expect(screen.getByRole('heading', { name: 'Administration' })).toBeInTheDocument();
    const nav = screen.getByRole('navigation', { name: "Sections de l'administration" });
    expect(nav).toHaveTextContent('Rôles');
    expect(nav).toHaveTextContent('Attributions');
    expect(nav).not.toHaveTextContent("Journal d'audit");
    expect(screen.getByTestId('outlet')).toBeInTheDocument();
  });

  it('home lists sections with descriptions', () => {
    renderApp(<AdminHome />, { permissions: [Permissions.statusesManage] });
    expect(screen.getByRole('link', { name: 'Statuts' })).toHaveAttribute(
      'href',
      '/app/administration/statuts',
    );
    expect(screen.getByText("Statuts d'adhésion personnalisables.")).toBeInTheDocument();
  });
});
