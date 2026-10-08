import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page, problem, renderApp } from '../../test/app';
import { occurrence } from '../../test/eventFixtures';
import { member, sites } from '../../test/fixtures';
import { PROJECT_ID, project } from '../../test/projectFixtures';
import { routerMock } from '../../test/routerMock';
import { formatSize } from './FilesTab';
import { ProjectDetailPage, projectTabs } from './ProjectDetailPage';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

afterEach(() => {
  vi.unstubAllGlobals();
  vi.clearAllMocks();
});

const P = `/v1/projects/${PROJECT_ID}`;
const base = {
  'GET /v1/authz/settings/sites': page(sites),
  'GET /v1/members/kc-9': member({ id: 'kc-9', display_name: 'Grace Hopper' }),
};

describe('ProjectDetailPage', () => {
  it('shows the overview and moves the status forward', async () => {
    const api = mockApi({
      ...base,
      [`GET ${P}`]: project({ customer_id: 'C1', status_changed_at: '2026-10-03T10:00:00Z' }),
      [`POST ${P}/status`]: project({ status: 'quoted' }),
    });
    renderApp(<ProjectDetailPage projectId={PROJECT_ID} />, {
      permissions: [Permissions.membersRead],
    });
    expect(await screen.findByRole('heading', { name: 'Robot danseur' })).toBeInTheDocument();
    expect(screen.getByText('Un robot pour la fête de la science')).toBeInTheDocument();
    expect(screen.getByText('Vous')).toBeInTheDocument();
    expect(screen.getByText('2 membres')).toBeInTheDocument();
    expect(screen.getByText('C1')).toBeInTheDocument();
    expect(await screen.findByText('Paris')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Passer au devis' }));
    expect(await screen.findByText('Devis', { selector: 'span' })).toBeInTheDocument();
    expect(api.find(`POST ${P}/status`)[0]?.body).toEqual({ status: 'quoted' });
    expect(screen.getByRole('link', { name: 'Modifier' })).toBeInTheDocument();
  });

  it('cancels, retries provisioning and deletes', async () => {
    const api = mockApi({
      ...base,
      [`GET ${P}`]: project({ roles: { state: 'pending', attempts: 2 } }),
      [`POST ${P}/provision`]: problem(503, 'unavailable'),
      [`POST ${P}/status`]: project({ status: 'cancelled' }),
      [`DELETE ${P}`]: noContent(),
    });
    renderApp(<ProjectDetailPage projectId={PROJECT_ID} />);
    expect(await screen.findByText(/en cours de création/)).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Réessayer maintenant' }));
    await waitFor(() => expect(api.find(`POST ${P}/provision`)).toHaveLength(1));

    await userEvent.click(screen.getByRole('button', { name: 'Annuler le projet' }));
    await userEvent.click(screen.getByRole('button', { name: /Confirmer.*Annuler le projet/ }));
    await waitFor(() =>
      expect(api.find(`POST ${P}/status`)[0]?.body).toEqual({ status: 'cancelled' }),
    );

    await userEvent.click(screen.getByRole('button', { name: 'Supprimer' }));
    await userEvent.type(screen.getByRole('textbox', { name: /saisissez/ }), 'Robot danseur');
    await userEvent.click(screen.getByRole('button', { name: /Confirmer.*Supprimer/ }));
    await waitFor(() => expect(routerMock.navigate).toHaveBeenCalledWith({ to: '/app/projects' }));
  });

  it('hides actions and tabs without capabilities', async () => {
    mockApi({
      ...base,
      [`GET ${P}`]: project({ capabilities: {}, owner_id: 'kc-2', owner_erased: true }),
    });
    renderApp(<ProjectDetailPage projectId={PROJECT_ID} />);
    expect(await screen.findByText('Ancien membre #kc-2')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Passer au devis' })).not.toBeInTheDocument();
    expect(screen.queryByRole('link', { name: 'Modifier' })).not.toBeInTheDocument();
    expect(screen.queryByRole('tab', { name: 'Fichiers' })).not.toBeInTheDocument();
    expect(screen.queryByRole('tab', { name: "Clés d'API" })).not.toBeInTheDocument();
    expect(projectTabs(project())).toHaveLength(9);
  });

  it('lists linked events and inventory items', async () => {
    const api = mockApi({
      ...base,
      [`GET ${P}`]: project(),
      'GET /v1/events/occurrences': page([
        occurrence({ title: 'Atelier montage', location: 'Salle B' }),
        occurrence({ id: 'b', busy: true, title: 'Réservé' }),
      ]),
      'GET /v1/inventory/items': page([
        { id: 'i1', name: 'Servo', status: 'available', short_code: 'A-1' },
      ]),
    });
    renderApp(<ProjectDetailPage projectId={PROJECT_ID} />, {
      permissions: [Permissions.eventsRead, Permissions.inventoryRead, Permissions.inventoryCreate],
    });
    await userEvent.click(await screen.findByRole('tab', { name: 'Événements' }));
    expect(await screen.findByRole('link', { name: 'Atelier montage' })).toBeInTheDocument();
    expect(screen.getByText('Créneau réservé')).toBeInTheDocument();
    expect(api.find('GET /v1/events/occurrences')[0]?.query.get('project')).toBe(PROJECT_ID);
    await userEvent.click(screen.getByRole('tab', { name: 'Inventaire' }));
    expect(await screen.findByRole('link', { name: 'Servo' })).toBeInTheDocument();
    expect(api.find('GET /v1/inventory/items')[0]?.query.get('project')).toBe(PROJECT_ID);
    expect(screen.getByRole('link', { name: 'Ajouter un article' })).toBeInTheDocument();
  });

  it('refuses events and inventory without read permissions', async () => {
    mockApi({ ...base, [`GET ${P}`]: project() });
    renderApp(<ProjectDetailPage projectId={PROJECT_ID} />);
    const tab = await screen.findByRole('tab', { name: 'Événements' });
    await userEvent.click(tab);
    expect(screen.getByText(/permission/)).toBeInTheDocument();
    await userEvent.keyboard('{ArrowRight}');
    expect(screen.getByRole('tab', { name: 'Inventaire' })).toHaveAttribute(
      'aria-selected',
      'true',
    );
    expect(screen.getByText(/permission/)).toBeInTheDocument();
  });

  it('lists, uploads, opens and deletes files', async () => {
    const open = vi.spyOn(window, 'open').mockImplementation(() => null);
    const file = {
      id: 'f1',
      owner: `atl:projects:paris:project/${PROJECT_ID}`,
      site_id: 'paris',
      name: 'plan.pdf',
      content_type: 'application/pdf',
      size: 2048,
      variants: [],
      uploaded_by: 'kc-1',
      created_at: '2026-10-02T10:00:00Z',
    };
    const api = mockApi({
      ...base,
      [`GET ${P}`]: project(),
      'GET /v1/files': page([file]),
      'POST /v1/files': file,
      'GET /v1/files/f1/url': { url: 'https://s3/f1', variant: 'original', expires_at: 'x' },
      'DELETE /v1/files/f1': noContent(),
    });
    renderApp(<ProjectDetailPage projectId={PROJECT_ID} />);
    await userEvent.click(await screen.findByRole('tab', { name: 'Fichiers' }));
    await userEvent.click(await screen.findByRole('button', { name: 'plan.pdf' }));
    await waitFor(() => expect(open).toHaveBeenCalledWith('https://s3/f1', '_blank', 'noopener'));
    expect(api.find('GET /v1/files')[0]?.query.get('owner')).toBe(file.owner);
    await userEvent.upload(
      screen.getByLabelText('Ajouter un fichier'),
      new File(['x'], 'a.pdf', { type: 'application/pdf' }),
    );
    await waitFor(() => expect(api.find('POST /v1/files')).toHaveLength(1));
    await userEvent.click(screen.getByRole('button', { name: 'Supprimer' }));
    await userEvent.click(screen.getByRole('button', { name: /Confirmer/ }));
    await waitFor(() => expect(api.find('DELETE /v1/files/f1')).toHaveLength(1));
    expect(formatSize(3 * 1024 * 1024, 'en')).toBe('3 MB');
    expect(formatSize(12, 'en')).toBe('12 B');
  });
});
