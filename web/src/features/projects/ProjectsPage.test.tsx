import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { type AppRenderOptions, mockApi, page, problem } from '../../test/app';
import { chooseOption } from '../../test/fields';
import { sites } from '../../test/fixtures';
import { PROJECT_ID, project } from '../../test/projectFixtures';
import { currentSearch, renderWithRouter } from '../../test/router';
import { parseProjectsSearch } from './overlays';
import { validateProject } from './ProjectFormModal';
import { ProjectsPage } from './ProjectsPage';
import {
  capable,
  formatCents,
  nextStatuses,
  parseEuros,
  parseTags,
  projectStatusTone,
} from './queries';

afterEach(() => {
  vi.unstubAllGlobals();
});

const P = `/v1/projects/${PROJECT_ID}`;
const writer = [Permissions.projectsRead, Permissions.projectsCreate];

function renderPage(url: string, options: AppRenderOptions = {}) {
  return renderWithRouter(<ProjectsPage />, { url, permissions: writer, ...options });
}

describe('project helpers', () => {
  it('computes transitions, tones, money, tags and search params', () => {
    expect(nextStatuses('draft')).toEqual(['quoted', 'in_progress', 'cancelled']);
    expect(nextStatuses('closed')).toEqual([]);
    expect(projectStatusTone('cancelled')).toBe('error');
    expect(projectStatusTone('in_progress')).toBe('brand');
    expect(projectStatusTone('closed')).toBe('gray');
    expect(parseEuros('12,5')).toBe(1250);
    expect(parseEuros('-3')).toBe(-300);
    expect(parseEuros('1.234')).toBeUndefined();
    expect(formatCents(1250, 'en')).toBe('€12.50');
    expect(parseTags(' a, b ,a,, ')).toEqual(['a', 'b']);
    expect(capable(project(), 'update')).toBe(true);
    expect(capable(project({ capabilities: undefined }), 'update')).toBe(false);
    expect(parseProjectsSearch({ panel: 'project', id: 'P', modal: 'nope', sub: '' })).toEqual({
      panel: 'project',
      id: 'P',
      tab: undefined,
      modal: undefined,
      project: undefined,
      sub: undefined,
    });
  });

  it('validates project values', () => {
    expect(
      validateProject({ name: ' ', description: '', site_id: '', customer_id: 'x', tags: '' }),
    ).toEqual({ name: 'required', site_id: 'required', customer_id: 'invalid' });
    expect(
      validateProject({
        name: 'n'.repeat(201),
        description: 'd'.repeat(5001),
        site_id: 'paris',
        customer_id: '',
        tags: 't'.repeat(33),
      }),
    ).toEqual({ name: 'max', description: 'max', tags: 'max' });
  });
});

describe('ProjectsPage', () => {
  it('lists my projects then applies filters', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      'GET /v1/authz/settings/sites': page(sites),
      'GET /v1/projects': (c: { query: URLSearchParams }) =>
        c.query.get('mine')
          ? page([project({ status: 'in_progress' })], 'n2')
          : page([project({ id: 'X', name: 'Fresque', tags: [] })]),
    });
    renderPage('/app/projects');
    const table = await screen.findByRole('grid', { name: 'Projets' });
    expect(await within(table).findByText('Robot danseur')).toBeInTheDocument();
    expect(within(table).getByText('En cours')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Nouveau projet' })).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Tous' }));
    expect(await within(table).findByText('Fresque')).toBeInTheDocument();
    await chooseOption(user, 'Statut', 'Devis');
    await chooseOption(user, 'Site', 'Lyon');
    await user.type(screen.getByRole('textbox', { name: 'Étiquette' }), 'bois');
    await user.type(screen.getByRole('searchbox'), 'fre');
    await waitFor(() => {
      const q = api.find('GET /v1/projects').at(-1)?.query;
      expect(Object.fromEntries(q ?? [])).toEqual({
        status: 'quoted',
        site: 'lyon',
        tag: 'bois',
        q: 'fre',
        limit: '25',
      });
    });
    await user.click(screen.getByRole('button', { name: 'Réinitialiser les filtres' }));
    await waitFor(() =>
      expect(Object.fromEntries(api.find('GET /v1/projects').at(-1)?.query ?? [])).toEqual({
        limit: '25',
      }),
    );
  });

  it('shows the empty state without create rights', async () => {
    mockApi({ 'GET /v1/projects': page([]) });
    renderPage('/app/projects', { permissions: [Permissions.projectsRead] });
    expect(await screen.findByText('Aucun projet ne correspond à ces critères.')).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Nouveau projet' })).not.toBeInTheDocument();
  });

  it('opens a project in the slide-out from its row', async () => {
    const user = userEvent.setup();
    mockApi({
      'GET /v1/authz/settings/sites': page(sites),
      'GET /v1/projects': page([project()]),
      [`GET ${P}`]: project(),
    });
    const { router } = renderPage('/app/projects');
    await user.click(await screen.findByText('Robot danseur'));
    expect(await screen.findByRole('dialog', { name: 'Robot danseur' })).toBeInTheDocument();
    expect(currentSearch(router)).toBe(`?panel=project&id=${PROJECT_ID}`);
    await user.click(screen.getByRole('tab', { name: 'Besoins' }));
    await waitFor(() => expect(currentSearch(router)).toContain('tab=needs'));
  });

  it('edits from the row menu', async () => {
    const user = userEvent.setup();
    mockApi({
      'GET /v1/authz/settings/sites': page(sites),
      'GET /v1/projects': page([project()]),
      [`GET ${P}`]: project(),
    });
    const { router } = renderPage('/app/projects');
    await user.click(await screen.findByRole('button', { name: 'Actions' }));
    await user.click(await screen.findByRole('menuitem', { name: 'Modifier' }));
    expect(await screen.findByRole('dialog', { name: 'Modifier le projet' })).toBeInTheDocument();
    expect(currentSearch(router)).toBe(`?modal=project-edit&project=${PROJECT_ID}`);
  });
});

describe('ProjectFormModal', () => {
  it('validates then creates a project and opens it', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      'GET /v1/authz/settings/sites': page(sites),
      'GET /v1/projects': page([]),
      'POST /v1/projects': project(),
      [`GET ${P}`]: project(),
    });
    const { router } = renderPage('/app/projects?modal=project-new');
    const dialog = await screen.findByRole('dialog', { name: 'Nouveau projet' });
    await user.click(within(dialog).getByRole('button', { name: 'Créer le projet' }));
    expect(screen.getAllByText('Ce champ est obligatoire.')).toHaveLength(2);
    await user.type(screen.getByRole('textbox', { name: 'Nom' }), 'Robot danseur');
    await chooseOption(user, /Choisir un site/, 'Paris');
    await user.type(screen.getByRole('textbox', { name: 'Étiquettes' }), 'robotique, bois');
    await user.click(screen.getByRole('button', { name: 'Créer le projet' }));
    await waitFor(() => expect(api.find('POST /v1/projects')).toHaveLength(1));
    expect(api.find('POST /v1/projects')[0]?.body).toEqual({
      name: 'Robot danseur',
      description: '',
      site_id: 'paris',
      tags: ['robotique', 'bois'],
    });
    await waitFor(() => expect(currentSearch(router)).toBe(`?panel=project&id=${PROJECT_ID}`));
  });

  it('edits a project and reports server errors', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      'GET /v1/authz/settings/sites': page(sites),
      'GET /v1/projects': page([]),
      [`GET ${P}`]: project(),
      [`PATCH ${P}`]: problem(422, 'validation', { fields: { name: 'max' } }),
    });
    renderPage(`/app/projects?modal=project-edit&project=${PROJECT_ID}`);
    const name = await screen.findByRole('textbox', { name: 'Nom' });
    await user.type(name, ' 2');
    await user.click(screen.getByRole('button', { name: 'Enregistrer' }));
    expect(await screen.findByText('Valeur trop longue.')).toBeInTheDocument();
    expect(api.find(`PATCH ${P}`)[0]?.body).toMatchObject({
      name: 'Robot danseur 2',
      customer_id: '',
    });
  });

  it('refuses edition without the capability', async () => {
    mockApi({ 'GET /v1/projects': page([]), [`GET ${P}`]: project({ capabilities: {} }) });
    renderPage(`/app/projects?modal=project-edit&project=${PROJECT_ID}`);
    expect(await screen.findByText(/autoris|permission/i)).toBeInTheDocument();
  });
});
