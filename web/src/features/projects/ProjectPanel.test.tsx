import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { type AppRenderOptions, mockApi, noContent, page, problem } from '../../test/app';
import { occurrence } from '../../test/eventFixtures';
import { member, sites } from '../../test/fixtures';
import { PROJECT_ID, project } from '../../test/projectFixtures';
import { currentSearch, renderWithRouter } from '../../test/router';
import { formatSize } from '../common/OwnerFiles';
import { ProjectPanel, projectTabs } from './ProjectPanel';

function openPanel(tab?: string, options: AppRenderOptions = {}) {
  const url = `/app/projects?panel=project&id=${PROJECT_ID}${tab ? `&tab=${tab}` : ''}`;
  return renderWithRouter(<ProjectPanel />, { url, ...options });
}

const P = `/v1/projects/${PROJECT_ID}`;
const base = {
  'GET /v1/authz/settings/sites': page(sites),
  'GET /v1/members/kc-9': member({ id: 'kc-9', display_name: 'Grace Hopper' }),
};

describe('ProjectPanel', () => {
  it('shows the overview and moves the status forward', async () => {
    const api = mockApi({
      ...base,
      [`GET ${P}`]: project({ customer_id: 'C1', status_changed_at: '2026-10-03T10:00:00Z' }),
      [`POST ${P}/status`]: project({ status: 'quoted' }),
      'GET /v1/finance/customers/C1': { id: 'C1', kind: 'company', name: 'Mairie' },
    });
    const user = userEvent.setup();
    const { router } = openPanel(undefined, {
      permissions: [Permissions.membersRead, Permissions.customerRead],
    });
    expect(await screen.findByRole('dialog', { name: 'Robot danseur' })).toBeInTheDocument();
    expect(screen.getByText('Un robot pour la fête de la science')).toBeInTheDocument();
    expect(screen.getByText('Vous')).toBeInTheDocument();
    expect(screen.getByText('2 membres')).toBeInTheDocument();
    expect(await screen.findByRole('link', { name: 'Mairie' })).toBeInTheDocument();
    expect(await screen.findByText('Paris')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Passer au devis' }));
    expect(await screen.findByText('Devis')).toBeInTheDocument();
    expect(api.find(`POST ${P}/status`)[0]?.body).toEqual({ status: 'quoted' });
    await user.click(screen.getByRole('button', { name: 'Modifier' }));
    await waitFor(() =>
      expect(currentSearch(router)).toBe(
        `?panel=project&id=${PROJECT_ID}&modal=project-edit&project=${PROJECT_ID}`,
      ),
    );
  });

  it('keeps the customer from people who may not read customers', async () => {
    const api = mockApi({ ...base, [`GET ${P}`]: project({ customer_id: 'C1' }) });
    openPanel(undefined, { permissions: [Permissions.membersRead] });
    expect(await screen.findByText('2 membres')).toBeInTheDocument();
    expect(screen.queryByText('C1')).not.toBeInTheDocument();
    expect(api.find('GET /v1/finance/customers/C1')).toHaveLength(0);
  });

  it('cancels, retries provisioning and deletes', async () => {
    const api = mockApi({
      ...base,
      [`GET ${P}`]: project({ roles: { state: 'pending', attempts: 2 } }),
      [`POST ${P}/provision`]: problem(503, 'unavailable'),
      [`POST ${P}/status`]: project({ status: 'cancelled' }),
      [`DELETE ${P}`]: noContent(),
    });
    const user = userEvent.setup();
    const { router } = openPanel();
    expect(await screen.findByText(/en cours de création/)).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Réessayer maintenant' }));
    await waitFor(() => expect(api.find(`POST ${P}/provision`)).toHaveLength(1));

    await user.click(screen.getByRole('button', { name: 'Annuler le projet' }));
    const cancel = await screen.findByRole('dialog', { name: 'Annuler le projet' });
    await user.click(within(cancel).getByRole('button', { name: 'Annuler le projet' }));
    await waitFor(() =>
      expect(api.find(`POST ${P}/status`)[0]?.body).toEqual({ status: 'cancelled' }),
    );

    await user.click(screen.getByRole('button', { name: 'Supprimer' }));
    const confirm = await screen.findByRole('dialog', { name: 'Supprimer le projet' });
    await user.type(within(confirm).getByRole('textbox'), 'Robot danseur');
    await user.click(within(confirm).getByRole('button', { name: 'Supprimer' }));
    await waitFor(() => expect(api.find(`DELETE ${P}`)).toHaveLength(1));
    await waitFor(() => expect(currentSearch(router)).toBe(''));
  });

  it('hides actions and tabs without capabilities', async () => {
    mockApi({
      ...base,
      [`GET ${P}`]: project({ capabilities: {}, owner_id: 'kc-2', owner_erased: true }),
    });
    openPanel();
    expect(await screen.findByText('Ancien membre #kc-2')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Passer au devis' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Modifier' })).not.toBeInTheDocument();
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
    openPanel('events', {
      permissions: [Permissions.eventsRead, Permissions.inventoryRead, Permissions.inventoryCreate],
    });
    expect(await screen.findByRole('link', { name: 'Atelier montage' })).toBeInTheDocument();
    expect(screen.getByText('Créneau réservé')).toBeInTheDocument();
    expect(api.find('GET /v1/events/occurrences')[0]?.query.get('project')).toBe(PROJECT_ID);
    await userEvent.click(screen.getByRole('tab', { name: 'Inventaire' }));
    expect(await screen.findByRole('link', { name: /Servo/ })).toBeInTheDocument();
    expect(api.find('GET /v1/inventory/items')[0]?.query.get('project')).toBe(PROJECT_ID);
    expect(screen.getByRole('link', { name: 'Ajouter un article' })).toBeInTheDocument();
  });

  it('refuses events and inventory without read permissions', async () => {
    mockApi({ ...base, [`GET ${P}`]: project() });
    openPanel();
    const tab = await screen.findByRole('tab', { name: 'Événements' });
    await userEvent.click(tab);
    expect(await screen.findByText(/permission/)).toBeInTheDocument();
    await userEvent.keyboard('{ArrowRight}');
    await waitFor(() =>
      expect(screen.getByRole('tab', { name: 'Inventaire' })).toHaveAttribute(
        'aria-selected',
        'true',
      ),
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
    const user = userEvent.setup();
    openPanel('files');
    await user.click(await screen.findByRole('button', { name: 'plan.pdf' }));
    await waitFor(() => expect(open).toHaveBeenCalledWith('https://s3/f1', '_blank', 'noopener'));
    expect(api.find('GET /v1/files')[0]?.query.get('owner')).toBe(file.owner);
    const input = document.querySelector('input[type="file"]') as HTMLInputElement;
    await user.upload(input, new File(['x'], 'a.pdf', { type: 'application/pdf' }));
    await waitFor(() => expect(api.find('POST /v1/files')).toHaveLength(1));
    await user.click(screen.getByRole('button', { name: 'Actions' }));
    await user.click(await screen.findByRole('menuitem', { name: 'Supprimer' }));
    await user.click(await screen.findByRole('button', { name: 'Supprimer' }));
    await waitFor(() => expect(api.find('DELETE /v1/files/f1')).toHaveLength(1));
    expect(formatSize(3 * 1024 * 1024, 'en')).toBe('3 MB');
    expect(formatSize(12, 'en')).toBe('12 B');
  });
});
