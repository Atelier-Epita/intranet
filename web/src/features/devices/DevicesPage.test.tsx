import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, page, problem } from '../../test/app';
import { device, deviceBase, job } from '../../test/deviceFixtures';
import { chooseOption } from '../../test/fields';
import { currentSearch, renderWithRouter } from '../../test/router';
import { AGENT_BUILD, agentEnv } from './AgentSetup';
import { DevicesPage } from './DevicesPage';
import { LabelQueuePage } from './LabelQueuePage';
import { parseDevicesSearch } from './overlays';
import { cancellable, parsePayload, retryable, statusTone, validMoonrakerUrl } from './queries';
import { registerInput } from './RegisterModal';

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

const MANAGER = [
  Permissions.devicesRead,
  Permissions.devicesCreate,
  Permissions.devicesUpdate,
  Permissions.devicesDelete,
  Permissions.jobSubmit,
];

describe('helpers', () => {
  it('validates payloads, URLs, job actions, tones and search params', () => {
    expect(parsePayload('{"a":1}').payload).toEqual({ a: 1 });
    expect(parsePayload('').payload).toEqual({});
    expect(parsePayload('[1]').error).toBe('format');
    expect(parsePayload('nope').error).toBe('format');
    expect(parsePayload(`{"a":"${'x'.repeat(17000)}"}`).error).toBe('max');
    expect(validMoonrakerUrl('http://voron.local:7125')).toBe(true);
    expect(validMoonrakerUrl('ftp://x')).toBe(false);
    expect(validMoonrakerUrl('nope')).toBe(false);
    expect(cancellable('queued')).toBe(true);
    expect(cancellable('done')).toBe(false);
    expect(retryable('failed', 'label')).toBe(true);
    expect(retryable('failed', 'manual')).toBe(false);
    expect(statusTone('online')).toBe('success');
    expect(statusTone('failed')).toBe('error');
    expect(statusTone('running')).toBe('brand');
    expect(statusTone('delivered')).toBe('blue');
    expect(statusTone('pending')).toBe('warning');
    expect(statusTone('queued')).toBe('gray');
    expect(parseDevicesSearch({ panel: 'device', id: 'D1', modal: 'nope', sub: '' })).toEqual({
      panel: 'device',
      id: 'D1',
      tab: undefined,
      modal: undefined,
      sub: undefined,
    });
  });

  it('validates registrations and builds the agent environment', () => {
    const base = {
      kind: 'other' as const,
      name: ' Pi ',
      site_id: 'paris',
      location_id: '',
      model: '',
    };
    expect(registerInput(base).input).toEqual({ kind: 'other', name: 'Pi', site_id: 'paris' });
    expect(registerInput({ ...base, name: '', site_id: '' }).errors).toEqual({
      name: 'required',
      site_id: 'required',
    });
    expect(
      registerInput({ ...base, name: 'x'.repeat(101), model: 'y'.repeat(101) }).errors,
    ).toEqual({ name: 'max', model: 'max' });
    expect(agentEnv('atl_k', 'https://api')).toContain('DEVICES_API_KEY=atl_k');
    expect(AGENT_BUILD).toContain('GOARCH=arm64');
  });
});

describe('DevicesPage', () => {
  it('lists devices, filters, searches and opens the slide-out', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...deviceBase,
      'GET /v1/devices': page([
        device(),
        device({
          id: 'D2',
          name: 'Pi',
          kind: 'raspberry_pi',
          status: 'offline',
          last_seen_at: undefined,
          model: undefined,
        }),
      ]),
      'GET /v1/devices/D2': device({ id: 'D2', name: 'Pi', kind: 'raspberry_pi' }),
      'GET /v1/devices/jobs': page([]),
    });
    const { router } = renderWithRouter(<DevicesPage />, {
      url: '/app/devices',
      permissions: MANAGER,
    });
    expect(await screen.findByRole('rowheader', { name: /Brother QL/ })).toBeInTheDocument();
    expect(screen.getByText('Jamais vue')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: "File d'étiquettes" })).toBeInTheDocument();
    await chooseOption(user, 'Type', 'Imprimante 3D');
    await chooseOption(user, 'Statut', 'Hors ligne');
    await waitFor(() =>
      expect(
        api
          .find('GET /v1/devices')
          .some((c) => c.query.get('kind') === 'printer_3d' && c.query.get('status') === 'offline'),
      ).toBe(true),
    );
    await user.type(screen.getByRole('searchbox'), 'pi');
    await waitFor(() => expect(screen.queryByRole('rowheader', { name: /Brother/ })).toBeNull());
    await user.click(screen.getByRole('button', { name: /Réinitialiser/ }));
    expect(await screen.findByRole('rowheader', { name: /Brother/ })).toBeInTheDocument();
    await user.click(screen.getByRole('rowheader', { name: /Pi/ }));
    await waitFor(() => expect(currentSearch(router)).toBe('?panel=device&id=D2'));
    expect(await screen.findByRole('dialog', { name: 'Pi' })).toBeInTheDocument();
  });

  it('shows an empty state without the register button for readers', async () => {
    mockApi({ ...deviceBase, 'GET /v1/devices': page([]) });
    renderWithRouter(<DevicesPage />, {
      url: '/app/devices',
      permissions: [Permissions.devicesRead],
    });
    expect(await screen.findByText(/Aucune machine/)).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Enregistrer une machine' })).toBeNull();
  });

  it('registers a device and shows the key once with setup instructions', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...deviceBase,
      'GET /v1/devices': page([]),
      'GET /v1/inventory/locations': page([{ id: 'L1', name: 'Atelier', site_id: 'paris' }]),
      'POST /v1/devices': {
        device: device({ id: 'D9', kind: 'raspberry_pi', name: 'Pi atelier' }),
        api_key: 'atl_secret_key',
      },
      'GET /v1/devices/D9': device({ id: 'D9', kind: 'raspberry_pi', name: 'Pi atelier' }),
      'GET /v1/devices/jobs': page([]),
    });
    const { router } = renderWithRouter(<DevicesPage />, {
      url: '/app/devices',
      permissions: MANAGER,
    });
    await user.click(await screen.findByRole('button', { name: 'Enregistrer une machine' }));
    const dialog = await screen.findByRole('dialog', { name: 'Nouvelle machine' });
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    expect(within(dialog).getAllByText(/obligatoire/i).length).toBeGreaterThan(0);
    await chooseOption(user, 'Type', 'Raspberry Pi');
    await user.type(within(dialog).getByRole('textbox', { name: /Nom/ }), 'Pi atelier');
    await chooseOption(user, 'Site', 'Paris');
    await chooseOption(user, /Niveau 1/, 'Atelier');
    await user.type(within(dialog).getByRole('textbox', { name: /Modèle/ }), 'Pi 5');
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    const creds = await screen.findByRole('dialog', { name: "Clé d'API de la machine" });
    expect(api.find('POST /v1/devices')[0]?.body).toEqual({
      kind: 'raspberry_pi',
      name: 'Pi atelier',
      site_id: 'paris',
      location_id: 'L1',
      model: 'Pi 5',
    });
    await user.click(within(creds).getByRole('button', { name: /Afficher/ }));
    expect(within(creds).getByText('atl_secret_key')).toBeInTheDocument();
    expect(within(creds).getByText(/DEVICES_AGENT_DRIVER=mock/)).toBeInTheDocument();
    await user.click(within(creds).getByRole('button', { name: 'Voir la machine' }));
    await waitFor(() => expect(currentSearch(router)).toBe('?panel=device&id=D9'));
  });

  it('shows server field errors on registration', async () => {
    const user = userEvent.setup();
    mockApi({
      ...deviceBase,
      'GET /v1/devices': page([]),
      'GET /v1/inventory/locations': page([]),
      'POST /v1/devices': () => problem(422, 'validation_failed', { fields: { name: 'max' } }),
    });
    renderWithRouter(<DevicesPage />, {
      url: '/app/devices?modal=device-new',
      permissions: MANAGER,
    });
    const dialog = await screen.findByRole('dialog', { name: 'Nouvelle machine' });
    await user.type(within(dialog).getByRole('textbox', { name: /Nom/ }), 'Pi');
    await chooseOption(user, 'Site', 'Paris');
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    expect(await within(dialog).findByText(/Corrigez les champs/)).toBeInTheDocument();
  });
});

describe('LabelQueuePage', () => {
  it('lists label jobs and cancels or retries them', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...deviceBase,
      'GET /v1/devices/jobs': page([
        job(),
        job({ id: 'J2', device_id: undefined, status: 'failed', attempts: 5, error: 'paper_out' }),
      ]),
      'POST /v1/devices/jobs/J1/cancel': job({ status: 'cancelled' }),
      'POST /v1/devices/jobs/J2/retry': () => problem(409, 'conflict'),
    });
    renderWithRouter(<LabelQueuePage />, { url: '/app/devices/labels', permissions: MANAGER });
    expect((await screen.findAllByText(/A-7K2 × 2/)).length).toBe(2);
    expect(screen.getByText(/En attente d'une étiqueteuse/)).toBeInTheDocument();
    expect(screen.getByText(/5 envois/)).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Voir la machine' })).toHaveAttribute(
      'href',
      '/app/devices?panel=device&id=D1',
    );
    expect(api.find('GET /v1/devices/jobs')[0]?.query.get('status')).toBe(
      'queued,delivered,running',
    );
    const [first, second] = screen.getAllByRole('button', { name: 'Actions' });
    await user.click(first as HTMLElement);
    await user.click(await screen.findByRole('menuitem', { name: 'Annuler' }));
    const confirm = await screen.findByRole('dialog', { name: 'Annuler cette tâche ?' });
    await user.click(within(confirm).getByRole('button', { name: 'Annuler la tâche' }));
    await waitFor(() => expect(api.find('POST /v1/devices/jobs/J1/cancel')).toHaveLength(1));
    await user.click(second as HTMLElement);
    await user.click(await screen.findByRole('menuitem', { name: 'Relancer' }));
    expect(await screen.findByRole('alert')).toBeInTheDocument();
    await chooseOption(user, 'Statut', 'Échouée');
    await waitFor(() =>
      expect(api.find('GET /v1/devices/jobs').some((c) => c.query.get('status') === 'failed')).toBe(
        true,
      ),
    );
  });
});
