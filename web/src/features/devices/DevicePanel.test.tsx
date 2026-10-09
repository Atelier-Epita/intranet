import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { type AppRenderOptions, mockApi, noContent, page } from '../../test/app';
import { device, deviceBase, job, print, printer } from '../../test/deviceFixtures';
import { currentSearch, renderWithRouter } from '../../test/router';
import { DevicePanel, deviceTabs } from './DevicePanel';
import { moonrakerInput } from './MoonrakerModal';

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

const MANAGER = [
  Permissions.devicesRead,
  Permissions.devicesUpdate,
  Permissions.devicesDelete,
  Permissions.jobSubmit,
  Permissions.deviceFileManage,
];

function openPanel(id: string, tab?: string, options: AppRenderOptions = { permissions: MANAGER }) {
  const url = `/app/devices?panel=device&id=${id}${tab ? `&tab=${tab}` : ''}`;
  return renderWithRouter(<DevicePanel />, { url, ...options });
}

async function rowAction(
  user: ReturnType<typeof userEvent.setup>,
  row: string | RegExp,
  action: string,
) {
  const tr = (await screen.findByText(row)).closest('tr') as HTMLElement;
  await user.click(within(tr).getByRole('button', { name: 'Actions' }));
  await user.click(await screen.findByRole('menuitem', { name: action }));
}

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

  it('lists the tabs of each kind', () => {
    expect(deviceTabs({ kind: 'printer_3d' })).toEqual(['status', 'prints']);
    expect(deviceTabs({ kind: 'cutter' })).toEqual(['status', 'logs', 'library']);
    expect(deviceTabs({ kind: 'other' })).toEqual(['status', 'jobs', 'logs', 'library']);
  });
});

describe('DevicePanel', () => {
  it('shows a label printer, edits, rotates its key, lists jobs and deletes it', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...deviceBase,
      'GET /v1/devices/D1': device(),
      'GET /v1/devices/jobs': page([job({ status: 'done' })]),
      'PATCH /v1/devices/D1': device({ name: 'QL 2' }),
      'POST /v1/devices/D1/credentials/rotate': { device: device(), api_key: 'atl_new_key' },
      'DELETE /v1/devices/D1': noContent(),
    });
    const { router } = openPanel('D1');
    expect(await screen.findByRole('dialog', { name: 'Brother QL' })).toBeInTheDocument();
    expect(screen.getByText('agent_version')).toBeInTheDocument();
    expect(screen.getByText(/abcd1234/)).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Modifier' }));
    await waitFor(() =>
      expect(currentSearch(router)).toBe('?panel=device&id=D1&modal=device-edit'),
    );
    const edit = await screen.findByRole('dialog', { name: 'Réglages' });
    const name = within(edit).getByRole('textbox', { name: /Nom/ });
    await user.clear(name);
    await user.click(within(edit).getByRole('button', { name: 'Enregistrer' }));
    expect(within(edit).getByText(/obligatoire/i)).toBeInTheDocument();
    await user.type(name, 'QL 2');
    await user.click(within(edit).getByRole('switch', { name: /Machine désactivée/ }));
    await user.click(within(edit).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() =>
      expect(api.find('PATCH /v1/devices/D1')[0]?.body).toEqual({
        name: 'QL 2',
        model: 'QL-820',
        disabled: true,
        version: 3,
      }),
    );
    await waitFor(() => expect(currentSearch(router)).toBe('?panel=device&id=D1'));

    await user.click(await screen.findByRole('button', { name: 'Renouveler la clé' }));
    const rotate = await screen.findByRole('dialog', { name: 'Renouveler la clé' });
    await user.click(within(rotate).getByRole('button', { name: 'Renouveler la clé' }));
    const creds = await screen.findByRole('dialog', { name: "Clé d'API de la machine" });
    expect(within(creds).getByText(/Clé d'API de « Brother QL »/)).toBeInTheDocument();
    await user.click(within(creds).getByRole('button', { name: "J'ai noté la clé" }));
    await waitFor(() =>
      expect(screen.queryByRole('dialog', { name: "Clé d'API de la machine" })).toBeNull(),
    );

    await user.click(screen.getByRole('tab', { name: 'Tâches' }));
    expect(await screen.findByText('Terminée')).toBeInTheDocument();
    expect(api.find('GET /v1/devices/jobs')[0]?.query.get('device')).toBe('D1');
    await user.click(screen.getByRole('tab', { name: 'État' }));

    await user.click(await screen.findByRole('button', { name: 'Supprimer' }));
    const del = await screen.findByRole('dialog', { name: 'Supprimer la machine' });
    await user.click(within(del).getByRole('button', { name: 'Supprimer' }));
    await waitFor(() => expect(api.find('DELETE /v1/devices/D1')).toHaveLength(1));
    await waitFor(() => expect(currentSearch(router)).toBe(''));
  });

  it('hides the administration without permissions', async () => {
    mockApi({ ...deviceBase, 'GET /v1/devices/D1': device({ key_prefix: undefined }) });
    openPanel('D1', 'nope', { permissions: [Permissions.devicesRead] });
    expect(await screen.findByText('Aucune clé active.')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Modifier' })).toBeNull();
    expect(screen.queryByRole('button', { name: 'Supprimer' })).toBeNull();
    expect(screen.getByRole('tab', { name: 'État' })).toHaveAttribute('aria-selected', 'true');
  });

  it('shows a 3D printer, saves Moonraker settings, syncs and attributes prints', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...deviceBase,
      'GET /v1/devices/D3': printer,
      'GET /v1/inventory/items/IT1': { id: 'IT1', name: 'PLA noir', unit: 'g' },
      'GET /v1/members/directory': page([{ id: 'kc-1', display_name: 'Ada Lovelace' }]),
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
            reference: 'r',
            status: 'failed',
            error: 'rejected',
          },
        }),
      ]),
      'PUT /v1/devices/D3/moonraker': printer,
      'POST /v1/devices/D3/sync': { prints: 2 },
      'PUT /v1/devices/prints/P1/attribution': print({ user_id: 'kc-1' }),
      'POST /v1/devices/prints/P2/consume': print({ id: 'P2' }),
    });
    const { router } = openPanel('D3');
    expect(await screen.findByText('Impression en cours')).toBeInTheDocument();
    expect(screen.getByText(/42 %/)).toBeInTheDocument();
    expect(screen.getByText(/Moonraker injoignable/)).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Réglages Moonraker' }));
    const form = await screen.findByRole('dialog', { name: 'Moonraker' });
    expect(within(form).getByText(/jamais réaffichée/)).toBeInTheDocument();
    expect(within(form).getByText(/Une clé est enregistrée/)).toBeInTheDocument();
    const key = within(form).getByLabelText(/Clé d'API Moonraker/);
    expect(key).toHaveValue('');
    expect(key).toHaveAttribute('type', 'password');
    await user.type(key, 'secret');
    await user.click(within(form).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() =>
      expect(api.find('PUT /v1/devices/D3/moonraker')[0]?.body).toMatchObject({
        url: 'http://voron.local:7125',
        api_key: 'secret',
        filament_item_id: 'IT1',
      }),
    );
    await waitFor(() => expect(currentSearch(router)).toBe('?panel=device&id=D3'));

    await user.click(screen.getByRole('button', { name: 'Synchroniser' }));
    await waitFor(() => expect(api.find('POST /v1/devices/D3/sync')).toHaveLength(1));

    await user.click(screen.getByRole('tab', { name: 'Impressions' }));
    expect(await screen.findByText('benchy.gcode')).toBeInTheDocument();
    expect(screen.getByText('Non attribuée')).toBeInTheDocument();
    expect(screen.getByText(/stock insuffisant/)).toBeInTheDocument();
    await rowAction(user, 'cube.gcode', 'Relancer le déstockage');
    await waitFor(() => expect(api.find('POST /v1/devices/prints/P2/consume')).toHaveLength(1));

    await rowAction(user, 'benchy.gcode', 'Attribuer');
    const attribution = await screen.findByRole('dialog', {
      name: /Attribuer l'impression benchy/,
    });
    expect(
      within(attribution).getByRole('checkbox', { name: /Déstocker le filament/ }),
    ).toBeChecked();
    await user.click(within(attribution).getByRole('button', { name: 'Attribuer' }));
    await waitFor(() =>
      expect(api.find('PUT /v1/devices/prints/P1/attribution')[0]?.body).toEqual({
        user_id: 'kc-1',
        project_id: '',
        consume_filament: true,
      }),
    );

    await user.click(screen.getByRole('switch', { name: 'Non attribuées seulement' }));
    await waitFor(() =>
      expect(
        api.find('GET /v1/devices/D3/prints').some((c) => c.query.get('unattributed') === 'true'),
      ).toBe(true),
    );
  });

  it('opens a deep-linked attribution of a print not in the page', async () => {
    mockApi({
      ...deviceBase,
      'GET /v1/devices/D3': printer,
      'GET /v1/devices/D3/prints': page([]),
      'GET /v1/devices/prints/P9': print({ id: 'P9', filename: 'vase.gcode' }),
      'GET /v1/members/directory': page([]),
    });
    renderWithRouter(<DevicePanel />, {
      url: '/app/devices?panel=device&id=D3&tab=prints&modal=device-attribution&sub=P9',
      permissions: MANAGER,
    });
    expect(
      await screen.findByRole('dialog', { name: /Attribuer l'impression vase/ }),
    ).toBeInTheDocument();
  });
});
