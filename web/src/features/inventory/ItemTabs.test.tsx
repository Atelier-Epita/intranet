import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page, problem, renderApp } from '../../test/app';
import { imageFile, removeCamera } from '../../test/camera';
import { item } from '../../test/stockFixtures';
import { IssuesTab } from './IssuesTab';
import { MaintenanceTab } from './MaintenanceTab';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

const B = '/v1/inventory';
const plan = {
  id: 'p1',
  version: 1,
  item_id: 'i1',
  site_id: 'paris',
  title: 'Graissage',
  every_days: 30,
  every_uses: 1,
  active: true,
  next_due_at: '2026-11-01T10:00:00Z',
  open_task: { id: 't1', due_at: '2026-10-01T10:00:00Z' },
};

describe('MaintenanceTab', () => {
  it('lists plans read-only without the permission', async () => {
    mockApi({
      [`GET ${B}/maintenance/plans`]: page([{ ...plan, active: false, open_task: undefined }]),
    });
    renderApp(<MaintenanceTab item={item()} />, { permissions: [Permissions.inventoryRead] });
    expect(await screen.findByText('Graissage')).toBeInTheDocument();
    expect(screen.getByText('tous les 30 jours / toutes les 1 utilisation')).toBeInTheDocument();
    expect(screen.getByText('En pause')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Reprendre' })).not.toBeInTheDocument();
    expect(
      screen.queryByRole('heading', { name: 'Nouveau plan de maintenance' }),
    ).not.toBeInTheDocument();
  });

  it('completes tasks, pauses, deletes and creates plans', async () => {
    const api = mockApi({
      [`GET ${B}/maintenance/plans`]: page([plan]),
      [`POST ${B}/maintenance/tasks/t1/complete`]: plan,
      [`PATCH ${B}/maintenance/plans/p1`]: plan,
      [`DELETE ${B}/maintenance/plans/p1`]: noContent(),
      [`POST ${B}/maintenance/plans`]: problem(422, 'validation_failed'),
    });
    renderApp(<MaintenanceTab item={item()} />, {
      permissions: [Permissions.inventoryRead, Permissions.maintenanceManage],
    });
    expect(await screen.findByText(/Maintenance à faire/)).toBeInTheDocument();
    await userEvent.type(screen.getByLabelText('Notes de maintenance'), 'graissé');
    await userEvent.click(screen.getByRole('button', { name: 'Marquer comme faite' }));
    await waitFor(() =>
      expect(api.find(`POST ${B}/maintenance/tasks/t1/complete`)[0]?.body).toEqual({
        notes: 'graissé',
      }),
    );
    await userEvent.click(screen.getByRole('button', { name: 'Mettre en pause' }));
    await waitFor(() =>
      expect(api.find(`PATCH ${B}/maintenance/plans/p1`)[0]?.body).toEqual({ active: false }),
    );
    await userEvent.click(screen.getByRole('button', { name: 'Supprimer' }));
    await userEvent.click(screen.getByRole('button', { name: /Confirmer/ }));
    await waitFor(() => expect(api.find(`DELETE ${B}/maintenance/plans/p1`)).toHaveLength(1));

    const form = screen.getByRole('form', { name: 'Nouveau plan de maintenance' });
    const create = within(form).getByRole('button', { name: 'Créer le plan' });
    expect(create).toBeDisabled();
    await userEvent.type(within(form).getByLabelText('Intitulé'), 'Affûtage');
    await userEvent.type(within(form).getByLabelText('Toutes les N utilisations'), '10');
    await userEvent.click(create);
    expect(await screen.findByText('Certains champs sont invalides.')).toBeInTheDocument();
    expect(api.find(`POST ${B}/maintenance/plans`)[0]?.body).toEqual({
      item_id: 'i1',
      title: 'Affûtage',
      every_uses: 10,
    });
  });
});

const issue = {
  id: 'is1',
  version: 1,
  item_id: 'i1',
  site_id: 'paris',
  title: 'Mandrin bloqué',
  description: 'Ne serre plus',
  status: 'open' as const,
  photos: ['f1'],
  created_at: '2026-10-01T10:00:00Z',
};

describe('IssuesTab', () => {
  it('reports an issue, then uploads its photos with the issue as owner', async () => {
    removeCamera();
    URL.createObjectURL = vi.fn(() => 'blob:photo');
    URL.revokeObjectURL = vi.fn();
    const api = mockApi({
      [`GET ${B}/issues`]: page([]),
      'POST /v1/files': { id: 'f7' },
      [`POST ${B}/issues`]: { ...issue, id: 'is2', photos: [] },
      [`PATCH ${B}/issues/is2`]: { ...issue, id: 'is2', photos: ['f7'] },
    });
    renderApp(<IssuesTab item={item({ project_id: 'pr1' })} />, {
      permissions: [Permissions.inventoryRead, Permissions.issueReport],
    });
    expect(await screen.findByText('Aucun incident signalé.')).toBeInTheDocument();
    await userEvent.click(screen.getByText('Signaler un incident'));
    await userEvent.type(screen.getByLabelText('Résumé du problème'), 'Cassé');
    await userEvent.upload(screen.getByLabelText('Ajouter une photo'), imageFile());
    await userEvent.upload(screen.getByLabelText('Ajouter une photo'), imageFile());
    expect(screen.getByRole('img', { name: "Photo d'incident n° 2" })).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: "Retirer Photo d'incident n° 2" }));
    expect(api.find('POST /v1/files')).toHaveLength(0);
    await userEvent.click(screen.getByRole('button', { name: "Signaler l'incident" }));
    await waitFor(() => expect(api.find(`PATCH ${B}/issues/is2`)).toHaveLength(1));
    expect(api.find(`POST ${B}/issues`)[0]?.body).toEqual({ item_id: 'i1', title: 'Cassé' });
    const upload = api.find('POST /v1/files')[0]?.body as FormData;
    expect(upload.get('owner')).toBe('atl:inventory:paris:issue/is2');
    expect(upload.get('purpose')).toBe('issue');
    expect(upload.getAll('parents')).toEqual(['atl:projects:paris:project/pr1']);
    expect(api.find(`PATCH ${B}/issues/is2`)[0]?.body).toEqual({ photos: ['f7'] });
  });

  it('reports an issue without photos', async () => {
    const api = mockApi({
      [`GET ${B}/issues`]: page([]),
      [`POST ${B}/issues`]: { ...issue, id: 'is3', photos: [] },
    });
    renderApp(<IssuesTab item={item()} />, {
      permissions: [Permissions.inventoryRead, Permissions.issueReport],
    });
    await userEvent.click(await screen.findByText('Signaler un incident'));
    await userEvent.type(screen.getByLabelText('Résumé du problème'), 'Bruit');
    await userEvent.click(screen.getByRole('button', { name: "Signaler l'incident" }));
    await waitFor(() => expect(api.find(`POST ${B}/issues`)).toHaveLength(1));
    expect(api.find('POST /v1/files')).toHaveLength(0);
  });

  it('moves issues through their statuses', async () => {
    let status: string = 'open';
    const api = mockApi({
      [`GET ${B}/issues`]: () =>
        page([{ ...issue, status, resolution: status === 'resolved' ? 'Changé' : undefined }]),
      'GET /v1/files/f1/url': { url: 'https://s3/f1', variant: 'thumb', expires_at: '' },
      [`PUT ${B}/issues/is1/status`]: (c: { body: { status: string } }) => {
        status = c.body.status;
        return { ...issue, status };
      },
    });
    renderApp(<IssuesTab item={item()} />, {
      permissions: [Permissions.inventoryRead, Permissions.issueHandle],
    });
    expect(await screen.findByText('Ne serre plus')).toBeInTheDocument();
    expect(screen.queryByText('Signaler un incident')).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Prendre en charge' }));
    await userEvent.type(await screen.findByLabelText('Résolution'), 'Changé');
    await userEvent.click(screen.getByRole('button', { name: 'Marquer comme résolu' }));
    expect(await screen.findByText('Résolu')).toBeInTheDocument();
    expect(api.find(`PUT ${B}/issues/is1/status`).map((c) => c.body)).toEqual([
      { status: 'in_progress' },
      { status: 'resolved', resolution: 'Changé' },
    ]);
  });
});
