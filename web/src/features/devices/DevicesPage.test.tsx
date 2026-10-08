import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, page, problem, renderApp } from '../../test/app';
import { device, deviceBase, job } from '../../test/deviceFixtures';
import { AGENT_BUILD, agentEnv } from './AgentSetup';
import { DeviceRegisterPage, registerInput } from './DeviceRegisterPage';
import { DevicesLayout } from './DevicesLayout';
import { DevicesPage } from './DevicesPage';
import { LabelQueuePage } from './LabelQueuePage';
import { cancellable, parsePayload, retryable, statusClass, validMoonrakerUrl } from './queries';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

afterEach(() => {
  vi.unstubAllGlobals();
  vi.clearAllMocks();
});

const MANAGER = [
  Permissions.devicesRead,
  Permissions.devicesCreate,
  Permissions.devicesUpdate,
  Permissions.devicesDelete,
  Permissions.jobSubmit,
];

describe('helpers', () => {
  it('validates payloads, URLs and job actions', () => {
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
    expect(statusClass('online')).toContain('accent');
    expect(statusClass('failed')).toContain('danger');
    expect(statusClass('queued')).toBe('badge');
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
    ).toEqual({
      name: 'max',
      model: 'max',
    });
    expect(agentEnv('atl_k', 'https://api')).toContain('DEVICES_API_KEY=atl_k');
    expect(AGENT_BUILD).toContain('GOARCH=arm64');
  });
});

describe('DevicesPage', () => {
  it('lists devices and filters by kind and status', async () => {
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
    });
    renderApp(
      <>
        <DevicesLayout />
        <DevicesPage />
      </>,
      { permissions: MANAGER },
    );
    expect(await screen.findByRole('link', { name: 'Brother QL' })).toBeInTheDocument();
    expect(screen.getByText('Jamais vue')).toBeInTheDocument();
    expect(screen.getAllByRole('link', { name: 'Enregistrer une machine' }).length).toBe(2);
    await user.selectOptions(screen.getByLabelText('Type'), 'printer_3d');
    await user.selectOptions(screen.getByLabelText('Statut'), 'offline');
    await waitFor(() =>
      expect(
        api
          .find('GET /v1/devices')
          .some((c) => c.query.get('kind') === 'printer_3d' && c.query.get('status') === 'offline'),
      ).toBe(true),
    );
  });

  it('shows an empty state without the register link for readers', async () => {
    mockApi({ ...deviceBase, 'GET /v1/devices': page([]) });
    renderApp(<DevicesPage />, { permissions: [Permissions.devicesRead] });
    expect(await screen.findByText(/Aucune machine/)).toBeInTheDocument();
    expect(screen.queryByRole('link', { name: 'Enregistrer une machine' })).toBeNull();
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
    renderApp(<LabelQueuePage />, { permissions: MANAGER });
    expect((await screen.findAllByText(/A-7K2 × 2/)).length).toBe(2);
    expect(screen.getByText(/En attente d'une étiqueteuse/)).toBeInTheDocument();
    expect(screen.getByText(/5 envois/)).toBeInTheDocument();
    expect(api.find('GET /v1/devices/jobs')[0]?.query.get('status')).toBe(
      'queued,delivered,running',
    );
    await user.click(screen.getByRole('button', { name: 'Annuler' }));
    await waitFor(() => expect(api.find('POST /v1/devices/jobs/J1/cancel')).toHaveLength(1));
    await user.click(screen.getByRole('button', { name: 'Relancer' }));
    expect(await screen.findByRole('alert')).toBeInTheDocument();
    await user.selectOptions(screen.getByLabelText('Statut'), 'failed');
    await waitFor(() =>
      expect(api.find('GET /v1/devices/jobs').some((c) => c.query.get('status') === 'failed')).toBe(
        true,
      ),
    );
  });
});

describe('DeviceRegisterPage', () => {
  it('validates, registers and shows the key once with setup instructions', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...deviceBase,
      'GET /v1/inventory/locations': page([]),
      'POST /v1/devices': {
        device: device({ id: 'D9', kind: 'raspberry_pi', name: 'Pi atelier' }),
        api_key: 'atl_secret_key',
      },
    });
    renderApp(<DeviceRegisterPage />, { permissions: MANAGER });
    await user.click(screen.getByRole('button', { name: 'Enregistrer' }));
    expect(screen.getAllByText(/obligatoire/i).length).toBeGreaterThan(0);
    await user.selectOptions(screen.getByLabelText('Type'), 'raspberry_pi');
    await user.type(screen.getByLabelText(/Nom/), 'Pi atelier');
    await screen.findByRole('option', { name: 'Paris' });
    await user.selectOptions(screen.getByLabelText(/Site/), 'paris');
    await user.type(screen.getByLabelText('Modèle'), 'Pi 5');
    await user.click(screen.getByRole('button', { name: 'Enregistrer' }));
    expect(await screen.findByText('Machine enregistrée.')).toBeInTheDocument();
    expect(api.find('POST /v1/devices')[0]?.body).toEqual({
      kind: 'raspberry_pi',
      name: 'Pi atelier',
      site_id: 'paris',
      model: 'Pi 5',
    });
    await user.click(screen.getByRole('button', { name: /Afficher/ }));
    expect(screen.getByText('atl_secret_key')).toBeInTheDocument();
    expect(screen.getByText(/DEVICES_AGENT_DRIVER=mock/)).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Voir la machine' })).toBeInTheDocument();
  });

  it('shows server field errors', async () => {
    const user = userEvent.setup();
    mockApi({
      ...deviceBase,
      'GET /v1/inventory/locations': page([]),
      'POST /v1/devices': () => problem(422, 'validation_failed', { fields: { name: 'max' } }),
    });
    renderApp(<DeviceRegisterPage />, { permissions: MANAGER });
    await user.type(screen.getByLabelText(/Nom/), 'Pi');
    await screen.findByRole('option', { name: 'Paris' });
    await user.selectOptions(screen.getByLabelText(/Site/), 'paris');
    await user.click(screen.getByRole('button', { name: 'Enregistrer' }));
    expect(await screen.findByRole('alert')).toBeInTheDocument();
  });
});
