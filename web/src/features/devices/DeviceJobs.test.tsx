import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page, problem } from '../../test/app';
import { device, deviceBase, job } from '../../test/deviceFixtures';
import { chooseOption } from '../../test/fields';
import { currentSearch, renderWithRouter } from '../../test/router';
import { DevicePanel } from './DevicePanel';
import { logInput } from './JobModals';

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

const MANAGER = [
  Permissions.devicesRead,
  Permissions.devicesUpdate,
  Permissions.jobSubmit,
  Permissions.deviceFileManage,
];

const file = {
  id: 'F1',
  owner: 'atl:devices:paris:device/D4',
  site_id: 'paris',
  name: 'logo.svg',
  content_type: 'image/svg+xml',
  size: 2048,
  variants: [],
  uploaded_by: 'kc-1',
  created_at: '2026-10-01T08:00:00Z',
};

describe('logInput', () => {
  it('validates notes and consumables', () => {
    const base = { projectId: '', fileId: '', notes: '', rows: [{ itemId: '', quantity: '' }] };
    expect(logInput(base).input).toEqual({ consumables: [] });
    expect(logInput({ ...base, notes: 'x'.repeat(1001) }).errors.notes).toBe('max');
    expect(logInput({ ...base, rows: [{ itemId: 'I', quantity: '0' }] }).errors.consumables).toBe(
      'invalid',
    );
    expect(
      logInput({ ...base, projectId: 'P', rows: [{ itemId: 'I', quantity: '1,5' }] }).input,
    ).toEqual({
      project_id: 'P',
      consumables: [{ item_id: 'I', quantity: 1.5 }],
    });
  });
});

describe('DevicePanel jobs', () => {
  it('logs a manual job of a cutter and retries its stock movement', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...deviceBase,
      'GET /v1/devices/D4': device({ id: 'D4', kind: 'cutter', name: 'Cricut' }),
      'GET /v1/files': page([file]),
      'GET /v1/devices/jobs': page([
        job({
          id: 'J5',
          type: 'manual',
          status: 'done',
          notes: 'Stickers',
          consumables: [
            {
              item_id: 'IT2',
              quantity: 2,
              unit: 'sheet',
              reference: 'r',
              status: 'failed',
              error: 'forbidden',
            },
          ],
        }),
      ]),
      'POST /v1/devices/jobs/J5/consume': job({ id: 'J5' }),
      'GET /v1/inventory/items': page([
        { id: 'IT2', name: 'Vinyle', short_code: 'A-1', unit: 'sheet' },
      ]),
      'GET /v1/inventory/items/IT2': { id: 'IT2', name: 'Vinyle', unit: 'sheet' },
      'POST /v1/devices/D4/logs': job({ id: 'J6', type: 'manual', status: 'done' }),
    });
    const { router } = renderWithRouter(<DevicePanel />, {
      url: '/app/devices?panel=device&id=D4&tab=logs',
      permissions: MANAGER,
    });
    expect(await screen.findByText(/droit de mouvement de stock manquant/)).toBeInTheDocument();
    expect(api.find('GET /v1/devices/jobs')[0]?.query.get('type')).toBe('manual');
    await user.click(screen.getByRole('button', { name: 'Actions' }));
    await user.click(await screen.findByRole('menuitem', { name: 'Relancer le déstockage' }));
    await waitFor(() => expect(api.find('POST /v1/devices/jobs/J5/consume')).toHaveLength(1));

    await user.click(screen.getByRole('button', { name: 'Saisir un travail' }));
    await waitFor(() => expect(currentSearch(router)).toContain('modal=device-log'));
    const dialog = await screen.findByRole('dialog', { name: 'Saisir un travail' });
    await chooseOption(user, 'Motif utilisé', 'logo.svg');
    await user.type(within(dialog).getByRole('textbox', { name: 'Quantité de la ligne 1' }), '3');
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer le travail' }));
    expect(within(dialog).getByText(/Chaque consommable/)).toBeInTheDocument();
    await user.type(
      within(dialog).getByRole('combobox', { name: /Consommable de la ligne 1/ }),
      'Vin',
    );
    await user.click(await screen.findByRole('option', { name: /Vinyle/ }));
    await user.type(within(dialog).getByRole('textbox', { name: 'Notes' }), 'Autocollants');
    await user.click(within(dialog).getByRole('button', { name: 'Ajouter un consommable' }));
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer le travail' }));
    await waitFor(() =>
      expect(api.find('POST /v1/devices/D4/logs')[0]?.body).toEqual({
        file_id: 'F1',
        notes: 'Autocollants',
        consumables: [{ item_id: 'IT2', quantity: 3 }],
      }),
    );
    await waitFor(() => expect(currentSearch(router)).toBe('?panel=device&id=D4&tab=logs'));
  });

  it('manages the design library of a cutter', async () => {
    const user = userEvent.setup();
    const open = vi.fn();
    vi.stubGlobal('open', open);
    const api = mockApi({
      ...deviceBase,
      'GET /v1/devices/D4': device({ id: 'D4', kind: 'cutter', name: 'Cricut' }),
      'GET /v1/files': page([file]),
      'POST /v1/files': file,
      'GET /v1/files/F1/url': { url: 'https://s3/logo.svg' },
      'DELETE /v1/files/F1': noContent(),
    });
    const { container } = renderWithRouter(<DevicePanel />, {
      url: '/app/devices?panel=device&id=D4&tab=library',
      permissions: MANAGER,
    });
    expect(await screen.findByRole('button', { name: 'logo.svg' })).toBeInTheDocument();
    expect(api.find('GET /v1/files')[0]?.query.get('owner')).toBe('atl:devices:paris:device/D4');
    const input = (container.ownerDocument.querySelector('input[type=file]') ??
      undefined) as HTMLInputElement;
    await user.upload(input, new File(['<svg/>'], 'a.svg', { type: 'image/svg+xml' }));
    await waitFor(() => expect(api.find('POST /v1/files')).toHaveLength(1));
    await user.click(screen.getByRole('button', { name: 'logo.svg' }));
    await waitFor(() => expect(open).toHaveBeenCalled());
    await user.click(screen.getByRole('button', { name: 'Actions' }));
    await user.click(await screen.findByRole('menuitem', { name: 'Supprimer' }));
    const confirm = await screen.findByRole('dialog', { name: /Supprimer « logo.svg »/ });
    await user.click(within(confirm).getByRole('button', { name: 'Supprimer' }));
    await waitFor(() => expect(api.find('DELETE /v1/files/F1')).toHaveLength(1));
  });

  it('sends a generic job to a Raspberry Pi', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...deviceBase,
      'GET /v1/devices/D5': device({
        id: 'D5',
        kind: 'raspberry_pi',
        name: 'Pi',
        metadata: undefined,
      }),
      'GET /v1/devices/jobs': page([]),
      'POST /v1/devices/D5/jobs': () => problem(409, 'device_disabled'),
    });
    renderWithRouter(<DevicePanel />, {
      url: '/app/devices?panel=device&id=D5&tab=jobs',
      permissions: MANAGER,
    });
    expect(await screen.findByText('Aucune tâche.')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Envoyer une tâche' }));
    const dialog = await screen.findByRole('dialog', { name: 'Envoyer une tâche' });
    const payload = within(dialog).getByRole('textbox', { name: /Contenu/ });
    await user.clear(payload);
    await user.type(payload, '[[1]');
    await user.click(within(dialog).getByRole('button', { name: 'Envoyer' }));
    expect(api.find('POST /v1/devices/D5/jobs')).toHaveLength(0);
    await user.clear(payload);
    await user.type(payload, '{{"a":1}');
    await user.click(within(dialog).getByRole('button', { name: 'Envoyer' }));
    await waitFor(() =>
      expect(api.find('POST /v1/devices/D5/jobs')[0]?.body).toEqual({ payload: { a: 1 } }),
    );
    expect(await within(dialog).findByRole('alert')).toBeInTheDocument();
  });
});
