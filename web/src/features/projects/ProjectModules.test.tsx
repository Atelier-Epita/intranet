import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, page } from '../../test/app';
import { sites } from '../../test/fixtures';
import { PROJECT_ID, project } from '../../test/projectFixtures';
import { renderWithRouter } from '../../test/router';
import { modulesFor, moveAt } from './modules';
import { ProjectPanel, projectTabs } from './ProjectPanel';
import { ProjectsPage } from './ProjectsPage';

const P = `/v1/projects/${PROJECT_ID}`;
const can =
  (...granted: string[]) =>
  (p?: string) =>
    p !== undefined && granted.includes(p);

describe('modules of a project', () => {
  it('shows only its modules, in their order', () => {
    const p = project({ modules: ['files', 'needs'] });
    expect(projectTabs(p)).toEqual(['overview', 'files', 'needs', 'members', 'keys']);
    expect(projectTabs(project({ modules: [], capabilities: {} }))).toEqual(['overview']);
  });

  it('shows the production to those who may read it, or belong to the project', () => {
    const p = project({ modules: ['production'], capabilities: {} });
    expect(projectTabs(p)).toEqual(['overview']);
    expect(projectTabs(p, can(), 'kc-9')).toEqual(['overview', 'production']);
    expect(projectTabs(p, can(Permissions.projectItemRead))).toContain('production');
  });

  it('offers the production when there is something to produce', () => {
    expect(modulesFor(project())).not.toContain('production');
    expect(modulesFor(project({ order_id: 'O1' }))).toContain('production');
    expect(modulesFor(project({ modules: ['production'] }))).toContain('production');
  });

  it('moves within the list', () => {
    expect(moveAt(['a', 'b', 'c'], 0, 2)).toEqual(['b', 'c', 'a']);
    expect(moveAt(['a', 'b'], 0, -1)).toEqual(['a', 'b']);
  });

  it('opens on the default module', async () => {
    mockApi({
      [`GET ${P}`]: project({ default_module: 'needs' }),
      [`GET ${P}/needs`]: page([]),
    });
    renderWithRouter(<ProjectPanel />, { url: `/app/projects?panel=project&id=${PROJECT_ID}` });
    expect(await screen.findByRole('tab', { name: 'Besoins' })).toHaveAttribute(
      'aria-selected',
      'true',
    );
  });

  it('chooses and orders the modules, and says that the data is kept', async () => {
    const user = userEvent.setup();
    const p = project({ modules: ['needs', 'costs', 'files'] });
    const api = mockApi({
      'GET /v1/authz/settings/sites': page(sites),
      'GET /v1/projects': page([]),
      [`GET ${P}`]: p,
      [`PATCH ${P}`]: p,
    });
    renderWithRouter(<ProjectsPage />, {
      url: `/app/projects?modal=project-edit&project=${PROJECT_ID}`,
      permissions: [Permissions.projectsRead],
    });
    const list = await screen.findByRole('grid', { name: 'Modules affichés' });
    expect(within(list).getAllByRole('row')).toHaveLength(3);
    await user.click(screen.getByRole('button', { name: 'Descendre : Besoins' }));
    await user.click(screen.getByRole('button', { name: 'Retirer : Coûts' }));
    expect(screen.getByText(/Ne seront plus affichés : Coûts/)).toHaveTextContent(
      'Leurs données sont conservées',
    );
    await user.click(screen.getByRole('button', { name: 'Ajouter : Événements' }));
    await user.click(screen.getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() =>
      expect(api.find(`PATCH ${P}`)[0]?.body).toMatchObject({
        modules: ['needs', 'files', 'events'],
      }),
    );
  });
});
