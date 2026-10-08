import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page, problem, renderApp } from '../../test/app';
import { imageFile, removeCamera } from '../../test/camera';
import { item } from '../../test/stockFixtures';
import { IssuesTab } from './IssuesTab';
import { MaintenanceTab } from './MaintenanceTab';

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
    expect(screen.queryByRole('button', { name: /Actions du plan/ })).not.toBeInTheDocument();
    expect(
      screen.queryByRole('button', { name: 'Nouveau plan de maintenance' }),
    ).not.toBeInTheDocument();
  });

  it('completes tasks, pauses, deletes and creates plans', async () => {
    const user = userEvent.setup();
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
    await user.click(screen.getByRole('button', { name: 'Marquer comme faite' }));
    let dialog = await screen.findByRole('dialog', { name: 'Marquer comme faite' });
    await user.type(
      within(dialog).getByRole('textbox', { name: 'Notes de maintenance' }),
      'graissé',
    );
    await user.click(within(dialog).getByRole('button', { name: 'Marquer comme faite' }));
    await waitFor(() =>
      expect(api.find(`POST ${B}/maintenance/tasks/t1/complete`)[0]?.body).toEqual({
        notes: 'graissé',
      }),
    );

    await user.click(screen.getByRole('button', { name: 'Actions du plan « Graissage »' }));
    await user.click(await screen.findByRole('menuitem', { name: 'Mettre en pause' }));
    await waitFor(() =>
      expect(api.find(`PATCH ${B}/maintenance/plans/p1`)[0]?.body).toEqual({ active: false }),
    );
    await user.click(screen.getByRole('button', { name: 'Actions du plan « Graissage »' }));
    await user.click(await screen.findByRole('menuitem', { name: 'Supprimer' }));
    const confirm = await screen.findByRole('dialog', {
      name: 'Supprimer le plan « Graissage » ?',
    });
    await user.click(within(confirm).getByRole('button', { name: 'Supprimer' }));
    await waitFor(() => expect(api.find(`DELETE ${B}/maintenance/plans/p1`)).toHaveLength(1));

    await user.click(screen.getByRole('button', { name: 'Nouveau plan de maintenance' }));
    dialog = await screen.findByRole('dialog', { name: 'Nouveau plan de maintenance' });
    await user.click(within(dialog).getByRole('button', { name: 'Créer le plan' }));
    expect(await within(dialog).findByText('Ce champ est obligatoire.')).toBeInTheDocument();
    expect(api.find(`POST ${B}/maintenance/plans`)).toHaveLength(0);
    await user.type(within(dialog).getByRole('textbox', { name: /Intitulé/ }), 'Affûtage');
    await user.type(
      within(dialog).getByRole('spinbutton', { name: 'Toutes les N utilisations' }),
      '10',
    );
    await user.click(within(dialog).getByRole('button', { name: 'Créer le plan' }));
    expect(await within(dialog).findByRole('alert')).toBeInTheDocument();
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
    const user = userEvent.setup();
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
    await user.click(screen.getByRole('button', { name: 'Signaler un incident' }));
    const dialog = await screen.findByRole('dialog', { name: 'Signaler un incident' });
    await user.click(within(dialog).getByRole('button', { name: "Signaler l'incident" }));
    expect(await within(dialog).findByText('Ce champ est obligatoire.')).toBeInTheDocument();
    await user.type(within(dialog).getByRole('textbox', { name: /Résumé du problème/ }), 'Cassé');
    await user.upload(within(dialog).getByLabelText('Ajouter une photo'), imageFile());
    await user.upload(within(dialog).getByLabelText('Ajouter une photo'), imageFile());
    expect(within(dialog).getByRole('img', { name: "Photo d'incident n° 2" })).toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', { name: "Retirer Photo d'incident n° 2" }));
    expect(api.find('POST /v1/files')).toHaveLength(0);
    await user.click(within(dialog).getByRole('button', { name: "Signaler l'incident" }));
    await waitFor(() => expect(api.find(`PATCH ${B}/issues/is2`)).toHaveLength(1));
    expect(api.find(`POST ${B}/issues`)[0]?.body).toEqual({ item_id: 'i1', title: 'Cassé' });
    const upload = api.find('POST /v1/files')[0]?.body as FormData;
    expect(upload.get('owner')).toBe('atl:inventory:paris:issue/is2');
    expect(upload.get('purpose')).toBe('issue');
    expect(upload.getAll('parents')).toEqual(['atl:projects:paris:project/pr1']);
    expect(api.find(`PATCH ${B}/issues/is2`)[0]?.body).toEqual({ photos: ['f7'] });
  });

  it('moves issues through their statuses', async () => {
    const user = userEvent.setup();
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
    expect(screen.queryByRole('button', { name: 'Signaler un incident' })).not.toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Prendre en charge' }));
    await user.click(await screen.findByRole('button', { name: 'Marquer comme résolu' }));
    const dialog = await screen.findByRole('dialog', { name: 'Marquer comme résolu' });
    await user.type(within(dialog).getByRole('textbox', { name: 'Résolution' }), 'Changé');
    await user.click(within(dialog).getByRole('button', { name: 'Marquer comme résolu' }));
    expect(await screen.findByText('Résolu')).toBeInTheDocument();
    expect(api.find(`PUT ${B}/issues/is1/status`).map((c) => c.body)).toEqual([
      { status: 'in_progress' },
      { status: 'resolved', resolution: 'Changé' },
    ]);
  });
});
