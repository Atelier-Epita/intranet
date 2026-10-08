import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page, problem, renderApp } from '../../test/app';
import { device, deviceBase, job, print, printer } from '../../test/deviceFixtures';
import { routerMock } from '../../test/routerMock';
import { DeviceDetailPage } from './DeviceDetailPage';
import { moonrakerInput } from './MoonrakerForm';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

afterEach(() => {
  vi.unstubAllGlobals();
  vi.clearAllMocks();
});

const MANAGER = [
  Permissions.devicesRead,
  Permissions.devicesUpdate,
  Permissions.devicesDelete,
  Permissions.jobSubmit,
  Permissions.deviceFileManage,
];

describe('moonrakerInput', () => {
  const base = {
    url: 'http://voron.local:7125',
    enabled: true,
    apiKey: '',
    clearKey: false,
    itemId: '',
    gramsPerMeter: '',
  };
  it('keeps the stored key unless typed or cleared', () => {
    expect(moonrakerInput(base).input).toEqual({
      url: base.url,
      enabled: true,
      filament_item_id: '',
    });
    expect(moonrakerInput({ ...base, apiKey: 'k', gramsPerMeter: '2,5' }).input).toMatchObject({
      api_key: 'k',
      grams_per_meter: 2.5,
    });
    expect(moonrakerInput({ ...base, apiKey: 'k', clearKey: true }).input?.api_key).toBe('');
    expect(moonrakerInput({ ...base, url: '', gramsPerMeter: '-1' }).errors).toEqual({
      url: 'required',
      grams_per_meter: 'range',
    });
    expect(moonrakerInput({ ...base, url: 'ftp://x' }).errors.url).toBe('url');
  });
});

describe('DeviceDetailPage', () => {
  it('shows a label printer with its jobs, edits, rotates and deletes it', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...deviceBase,
      'GET /v1/devices/D1': device(),
      'GET /v1/devices/jobs': page([job({ status: 'done' })]),
      'PATCH /v1/devices/D1': device({ name: 'QL 2' }),
      'POST /v1/devices/D1/credentials/rotate': { device: device(), api_key: 'atl_new_key' },
      'DELETE /v1/devices/D1': noContent(),
    });
    renderApp(<DeviceDetailPage deviceId="D1" />, { permissions: MANAGER });
    expect(await screen.findByRole('heading', { name: 'Brother QL' })).toBeInTheDocument();
    expect(screen.getByText('agent_version')).toBeInTheDocument();
    expect(await screen.findByText('Terminée')).toBeInTheDocument();
    expect(api.find('GET /v1/devices/jobs')[0]?.query.get('device')).toBe('D1');

    const name = screen.getByLabelText(/Nom/);
    await user.clear(name);
    await user.click(screen.getByRole('button', { name: 'Enregistrer' }));
    expect(screen.getByText(/obligatoire/i)).toBeInTheDocument();
    await user.type(name, 'QL 2');
    await user.click(screen.getByLabelText(/Machine désactivée/));
    await user.click(screen.getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() =>
      expect(api.find('PATCH /v1/devices/D1')[0]?.body).toEqual({
        name: 'QL 2',
        model: 'QL-820',
        disabled: true,
        version: 3,
      }),
    );

    await user.click(screen.getByRole('button', { name: 'Renouveler la clé' }));
    await user.click(screen.getByRole('button', { name: 'Confirmer : Renouveler la clé' }));
    expect(await screen.findByText(/Clé d'API de « Brother QL »/)).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Supprimer' }));
    await user.click(screen.getByRole('button', { name: 'Confirmer : Supprimer' }));
    await waitFor(() => expect(routerMock.navigate).toHaveBeenCalledWith({ to: '/app/devices' }));
  });

  it('shows a 3D printer, saves Moonraker settings, syncs and attributes prints', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...deviceBase,
      'GET /v1/devices/D3': printer,
      'GET /v1/inventory/items/IT1': { id: 'IT1', name: 'PLA noir', unit: 'g' },
      'GET /v1/devices/D3/prints': page([
        print(),
        print({
          id: 'P2',
          filename: 'cube.gcode',
          user_id: 'kc-1',
          project_id: 'PR1',
          stock: {
            item_id: 'IT1',
            quantity: 12.5,
            unit: 'g',
            reference: 'devices:print:P2',
            status: 'failed',
            error: 'insufficient_stock',
          },
        }),
      ]),
      'PUT /v1/devices/D3/moonraker': printer,
      'POST /v1/devices/D3/sync': { prints: 2 },
      'PUT /v1/devices/prints/P1/attribution': print({ user_id: 'kc-1' }),
      'POST /v1/devices/prints/P2/consume': print({ id: 'P2' }),
    });
    renderApp(<DeviceDetailPage deviceId="D3" />, { permissions: MANAGER });
    expect(await screen.findByText('Impression en cours')).toBeInTheDocument();
    expect(screen.getByText(/42 %/)).toBeInTheDocument();
    expect(screen.getByText(/Moonraker injoignable/)).toBeInTheDocument();
    expect(screen.getByText(/Une clé est enregistrée/)).toBeInTheDocument();
    const key = screen.getByLabelText(/Clé d'API Moonraker/);
    expect(key).toHaveValue('');
    await user.type(key, 'secret');
    await user.click(screen.getAllByRole('button', { name: 'Enregistrer' })[0] as HTMLElement);
    await waitFor(() =>
      expect(api.find('PUT /v1/devices/D3/moonraker')[0]?.body).toMatchObject({
        url: 'http://voron.local:7125',
        api_key: 'secret',
        filament_item_id: 'IT1',
      }),
    );
    expect(await screen.findByText('Réglages Moonraker enregistrés.')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Synchroniser' }));
    expect(await screen.findByText('2 impressions synchronisées.')).toBeInTheDocument();

    expect(await screen.findByText('benchy.gcode', { selector: 'strong' })).toBeInTheDocument();
    expect(screen.getByText('Non attribuée')).toBeInTheDocument();
    expect(screen.getByText(/stock insuffisant/)).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Relancer le déstockage' }));
    await waitFor(() => expect(api.find('POST /v1/devices/prints/P2/consume')).toHaveLength(1));

    await user.click(screen.getAllByRole('button', { name: 'Attribuer' })[0] as HTMLElement);
    const form = screen.getByRole('form', { name: /Attribuer l'impression benchy/ });
    expect(within(form).getByLabelText(/Déstocker le filament/)).toBeChecked();
    await user.click(within(form).getByRole('button', { name: 'Attribuer' }));
    await waitFor(() =>
      expect(api.find('PUT /v1/devices/prints/P1/attribution')[0]?.body).toEqual({
        user_id: 'kc-1',
        project_id: '',
        consume_filament: true,
      }),
    );

    await user.click(screen.getByLabelText('Non attribuées seulement'));
    await waitFor(() =>
      expect(
        api.find('GET /v1/devices/D3/prints').some((c) => c.query.get('unattributed') === 'true'),
      ).toBe(true),
    );
  });

  it('shows a cutter library and logs a manual job with consumables', async () => {
    const user = userEvent.setup();
    const cutter = device({ id: 'D4', kind: 'cutter', name: 'Cricut' });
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
    const api = mockApi({
      ...deviceBase,
      'GET /v1/devices/D4': cutter,
      'GET /v1/files': page([file]),
      'POST /v1/files': file,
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
    renderApp(<DeviceDetailPage deviceId="D4" />, { permissions: MANAGER });
    expect((await screen.findAllByText('logo.svg')).length).toBeGreaterThan(0);
    expect(api.find('GET /v1/files')[0]?.query.get('owner')).toBe('atl:devices:paris:device/D4');
    await user.upload(
      screen.getByLabelText('Ajouter un motif'),
      new File(['<svg/>'], 'a.svg', { type: 'image/svg+xml' }),
    );
    await waitFor(() => expect(api.find('POST /v1/files')).toHaveLength(1));
    expect(await screen.findByText(/droit de mouvement de stock manquant/)).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Relancer le déstockage' }));
    await waitFor(() => expect(api.find('POST /v1/devices/jobs/J5/consume')).toHaveLength(1));

    await user.type(screen.getByLabelText('Quantité de la ligne 1'), '3');
    await user.click(screen.getByRole('button', { name: 'Enregistrer le travail' }));
    expect(screen.getByText(/Chaque consommable/)).toBeInTheDocument();
    await user.type(
      screen.getByLabelText(/Rechercher un article|ligne 1/i, { selector: 'input[type=search]' }),
      'Vin',
    );
    await user.click(await screen.findByRole('button', { name: /Vinyle/ }));
    await user.selectOptions(screen.getByLabelText('Motif utilisé'), 'F1');
    await user.type(screen.getByLabelText('Notes'), 'Autocollants');
    await user.click(screen.getByRole('button', { name: 'Ajouter un consommable' }));
    await user.click(screen.getByRole('button', { name: 'Enregistrer le travail' }));
    await waitFor(() =>
      expect(api.find('POST /v1/devices/D4/logs')[0]?.body).toEqual({
        file_id: 'F1',
        notes: 'Autocollants',
        consumables: [{ item_id: 'IT2', quantity: 3 }],
      }),
    );
    expect(await screen.findByText('Travail enregistré.')).toBeInTheDocument();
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
    renderApp(<DeviceDetailPage deviceId="D5" />, { permissions: MANAGER });
    const payload = await screen.findByLabelText(/Contenu/);
    await user.clear(payload);
    await user.type(payload, '[[1]');
    await user.click(screen.getByRole('button', { name: 'Envoyer' }));
    expect(api.find('POST /v1/devices/D5/jobs')).toHaveLength(0);
    await user.clear(payload);
    await user.type(payload, '{{"a":1}');
    await user.click(screen.getByRole('button', { name: 'Envoyer' }));
    await waitFor(() =>
      expect(api.find('POST /v1/devices/D5/jobs')[0]?.body).toEqual({ payload: { a: 1 } }),
    );
    expect(await screen.findByRole('alert')).toBeInTheDocument();
    expect(screen.getByText('Aucune tâche.')).toBeInTheDocument();
  });
});
