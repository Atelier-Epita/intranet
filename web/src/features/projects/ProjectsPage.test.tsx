import { fireEvent, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, page, problem, renderApp } from '../../test/app';
import { sites } from '../../test/fixtures';
import { PROJECT_ID, project } from '../../test/projectFixtures';
import { routerMock } from '../../test/routerMock';
import { ProjectCreatePage, ProjectEditPage, validateProject } from './ProjectFormPage';
import { ProjectsPage } from './ProjectsPage';
import {
  capable,
  formatCents,
  nextStatuses,
  parseEuros,
  parseTags,
  projectStatusClass,
} from './queries';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

afterEach(() => {
  vi.unstubAllGlobals();
  vi.clearAllMocks();
});

describe('project helpers', () => {
  it('computes transitions, badges, money and tags', () => {
    expect(nextStatuses('draft')).toEqual(['quoted', 'in_progress', 'cancelled']);
    expect(nextStatuses('closed')).toEqual([]);
    expect(projectStatusClass('cancelled')).toContain('danger');
    expect(projectStatusClass('in_progress')).toContain('accent');
    expect(projectStatusClass('closed')).toBe('badge');
    expect(parseEuros('12,5')).toBe(1250);
    expect(parseEuros('-3')).toBe(-300);
    expect(parseEuros('1.234')).toBeUndefined();
    expect(formatCents(1250, 'en')).toBe('€12.50');
    expect(parseTags(' a, b ,a,, ')).toEqual(['a', 'b']);
    expect(capable(project(), 'update')).toBe(true);
    expect(capable(project({ capabilities: undefined }), 'update')).toBe(false);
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
    const api = mockApi({
      'GET /v1/authz/settings/sites': page(sites),
      'GET /v1/projects': (c: { query: URLSearchParams }) =>
        c.query.get('mine')
          ? page([project({ status: 'in_progress' })], 'n2')
          : page([project({ id: 'X', name: 'Fresque', tags: [] })]),
    });
    renderApp(<ProjectsPage />, {
      permissions: [Permissions.projectsRead, Permissions.projectsCreate],
    });
    expect(await screen.findByRole('link', { name: 'Robot danseur' })).toBeInTheDocument();
    expect(screen.getByText('En cours', { selector: 'span' })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Nouveau projet' })).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Tous' }));
    expect(await screen.findByRole('link', { name: 'Fresque' })).toBeInTheDocument();
    fireEvent.change(screen.getByLabelText('Statut'), { target: { value: 'quoted' } });
    await screen.findByRole('option', { name: 'Lyon' });
    fireEvent.change(screen.getByLabelText('Site'), { target: { value: 'lyon' } });
    fireEvent.change(screen.getByLabelText('Étiquette'), { target: { value: 'bois' } });
    fireEvent.change(screen.getByRole('searchbox'), { target: { value: 'fre' } });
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
  });

  it('shows the empty state without create rights', async () => {
    mockApi({ 'GET /v1/projects': page([]) });
    renderApp(<ProjectsPage />, { permissions: [Permissions.projectsRead] });
    expect(await screen.findByText('Aucun projet ne correspond à ces critères.')).toBeVisible();
    expect(screen.queryByRole('link', { name: 'Nouveau projet' })).not.toBeInTheDocument();
  });
});

describe('ProjectFormPage', () => {
  it('validates then creates a project', async () => {
    const api = mockApi({
      'GET /v1/authz/settings/sites': page(sites),
      'POST /v1/projects': project(),
    });
    renderApp(<ProjectCreatePage />);
    await userEvent.click(screen.getByRole('button', { name: 'Créer le projet' }));
    expect(screen.getAllByText('Ce champ est obligatoire.')).toHaveLength(2);
    await userEvent.type(screen.getByLabelText(/^Nom/), 'Robot danseur');
    await screen.findByRole('option', { name: 'Paris' });
    fireEvent.change(screen.getByLabelText(/^Site/), { target: { value: 'paris' } });
    await userEvent.type(screen.getByLabelText('Étiquettes'), 'robotique, bois');
    await userEvent.click(screen.getByRole('button', { name: 'Créer le projet' }));
    await waitFor(() => expect(api.find('POST /v1/projects')).toHaveLength(1));
    expect(api.find('POST /v1/projects')[0]?.body).toEqual({
      name: 'Robot danseur',
      description: '',
      site_id: 'paris',
      tags: ['robotique', 'bois'],
    });
    await waitFor(() =>
      expect(routerMock.navigate).toHaveBeenCalledWith({
        to: '/app/projects/$projectId',
        params: { projectId: PROJECT_ID },
      }),
    );
  });

  it('edits a project and reports server errors', async () => {
    const api = mockApi({
      'GET /v1/authz/settings/sites': page(sites),
      [`GET /v1/projects/${PROJECT_ID}`]: project(),
      [`PATCH /v1/projects/${PROJECT_ID}`]: problem(422, 'validation', {
        fields: { name: 'max' },
      }),
    });
    renderApp(<ProjectEditPage projectId={PROJECT_ID} />);
    const name = await screen.findByLabelText(/^Nom/);
    await userEvent.type(name, ' 2');
    await userEvent.click(screen.getByRole('button', { name: 'Enregistrer' }));
    expect(await screen.findByText('Valeur trop longue.')).toBeInTheDocument();
    expect(api.find(`PATCH /v1/projects/${PROJECT_ID}`)[0]?.body).toMatchObject({
      name: 'Robot danseur 2',
      customer_id: '',
    });
  });

  it('refuses edition without the capability', async () => {
    mockApi({ [`GET /v1/projects/${PROJECT_ID}`]: project({ capabilities: {} }) });
    renderApp(<ProjectEditPage projectId={PROJECT_ID} />);
    expect(await screen.findByText(/autoris|permission/i)).toBeInTheDocument();
  });
});
