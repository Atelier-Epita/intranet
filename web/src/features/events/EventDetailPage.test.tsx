import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page, problem, renderApp } from '../../test/app';
import { calEvent } from '../../test/eventFixtures';
import { member, sites } from '../../test/fixtures';
import { routerMock } from '../../test/routerMock';
import { item } from '../../test/stockFixtures';
import { EventDetailPage } from './EventDetailPage';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

afterEach(() => {
  vi.unstubAllGlobals();
  routerMock.navigate.mockClear();
});

const ID = calEvent().id;
const E = `/v1/events/${ID}`;
const recurring = calEvent({
  created_by: 'kc-2',
  project_id: '01J0000000000000000000000P',
  item_ids: ['i1'],
  external_guests_allowed: true,
  invitees: { user_ids: ['kc-3'], role_ids: ['r1'], project_role_ids: ['pr1'] },
  invite_read_private_holders: true,
  show_as_busy: true,
  recurrence: { rrule: 'FREQ=WEEKLY;BYDAY=TH', exdates: ['2026-10-01T18:00:00+02:00'] },
});
const base = {
  'GET /v1/authz/settings/sites': page(sites),
  'GET /v1/members/kc-2': member({ id: 'kc-2', display_name: 'Grace Hopper' }),
  'GET /v1/members/kc-3': problem(404, 'not_found'),
  'GET /v1/authz/roles/r1': { id: 'r1', name: 'Bureau', scope: 'global', system: true, grants: [] },
  'GET /v1/inventory/items/i1': item({ name: 'Fer à souder' }),
};

describe('EventDetailPage', () => {
  it('shows details and removes a single occurrence', async () => {
    const api = mockApi({ ...base, [`GET ${E}`]: recurring, [`PATCH ${E}`]: recurring });
    renderApp(<EventDetailPage eventId={ID} at="2026-10-15T18:00:00+02:00" />, {
      permissions: [
        Permissions.eventsUpdate,
        Permissions.membersRead,
        Permissions.rolesRead,
        Permissions.inventoryRead,
      ],
    });
    expect(await screen.findByRole('heading', { name: 'Atelier soudure' })).toBeInTheDocument();
    expect(screen.getByText(/occurrence du/)).toBeInTheDocument();
    expect(screen.getByText('Toutes les semaines le jeudi')).toBeInTheDocument();
    expect(screen.getByText('(1 exception)')).toBeInTheDocument();
    expect(await screen.findByText('Grace Hopper')).toBeInTheDocument();
    expect(await screen.findByText('Bureau')).toBeInTheDocument();
    expect(await screen.findByText('Fer à souder')).toBeInTheDocument();
    expect(screen.getByText('kc-3')).toBeInTheDocument();
    expect(screen.getByText('pr1')).toBeInTheDocument();
    expect(screen.getByText('Oui')).toBeInTheDocument();
    expect(screen.getByText('Afficher comme réservé')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Modifier' })).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Supprimer la série' })).not.toBeInTheDocument();

    await userEvent.click(screen.getByRole('button', { name: 'Supprimer cette occurrence' }));
    await userEvent.click(screen.getByRole('button', { name: /Confirmer/ }));
    await waitFor(() => expect(api.find(`PATCH ${E}`)).toHaveLength(1));
    expect(api.find(`PATCH ${E}`)[0]?.body).toEqual({
      version: 2,
      recurrence: {
        rrule: 'FREQ=WEEKLY;BYDAY=TH',
        exdates: ['2026-10-01T18:00:00+02:00', '2026-10-15T18:00:00+02:00'],
      },
    });
    await waitFor(() => expect(routerMock.navigate).toHaveBeenCalled());
  });

  it('lets the creator delete a single event', async () => {
    const api = mockApi({
      ...base,
      [`GET ${E}`]: calEvent({
        all_day: true,
        starts_at: '2026-10-08T00:00:00+02:00',
        ends_at: '2026-10-09T00:00:00+02:00',
      }),
      [`DELETE ${E}`]: noContent(),
    });
    renderApp(<EventDetailPage eventId={ID} />, { lang: 'en' });
    expect(await screen.findByText(/Oct 8, 2026/)).toBeInTheDocument();
    expect(screen.getByText('No invitees.')).toBeInTheDocument();
    expect(screen.getByText('Ada Lovelace')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Delete' }));
    await userEvent.click(screen.getByRole('button', { name: /Delete/ }));
    await waitFor(() => expect(api.find(`DELETE ${E}`)).toHaveLength(1));
    expect(api.find(`DELETE ${E}`)[0]?.query.get('version')).toBe('2');
    await waitFor(() =>
      expect(routerMock.navigate).toHaveBeenCalledWith({ to: '/app/evenements' }),
    );
  });

  it('shows busy events redacted, without actions', async () => {
    mockApi({
      ...base,
      [`GET ${E}`]: calEvent({ busy: true, title: 'Réservé', created_by: '', item_ids: ['i1'] }),
    });
    renderApp(<EventDetailPage eventId={ID} />, { permissions: [Permissions.eventsUpdate] });
    expect(await screen.findByRole('heading', { name: 'Réservé' })).toBeInTheDocument();
    expect(screen.getByText(/détails de cet événement privé/)).toBeInTheDocument();
    expect(screen.queryByText('Apportez vos lunettes')).not.toBeInTheDocument();
    expect(screen.getByText('i1')).toBeInTheDocument();
    expect(screen.queryByRole('link', { name: 'Modifier' })).not.toBeInTheDocument();
  });

  it('reports a missing event and failed deletions', async () => {
    mockApi({ [`GET ${E}`]: problem(404, 'not_found') });
    renderApp(<EventDetailPage eventId={ID} />);
    expect(await screen.findByRole('alert')).toHaveTextContent(/introuvable|n'existe/i);
  });

  it('reloads the event when an occurrence exclusion hits a stale version', async () => {
    let version = 2;
    const api = mockApi({
      ...base,
      [`GET ${E}`]: () => ({ ...recurring, version }),
      [`PATCH ${E}`]: () => {
        version = 3;
        return problem(409, 'version_conflict');
      },
    });
    renderApp(<EventDetailPage eventId={ID} at="2026-10-15T18:00:00+02:00" />, {
      permissions: [Permissions.eventsUpdate],
    });
    await userEvent.click(
      await screen.findByRole('button', { name: 'Supprimer cette occurrence' }),
    );
    await userEvent.click(screen.getByRole('button', { name: /Confirmer/ }));
    expect(await screen.findByText(/dernière version vient d'être rechargée/)).toBeInTheDocument();
    await waitFor(() => expect(api.find(`GET ${E}`).length).toBeGreaterThan(1));
    expect(routerMock.navigate).not.toHaveBeenCalled();
    // The confirmation stays open; the retry sends the reloaded version.
    await userEvent.click(screen.getByRole('button', { name: /Confirmer/ }));
    await waitFor(() => expect(api.find(`PATCH ${E}`)).toHaveLength(2));
    expect(api.find(`PATCH ${E}`)[1]?.body).toMatchObject({ version: 3 });
  });

  it('shows the delete error', async () => {
    mockApi({ ...base, [`GET ${E}`]: calEvent(), [`DELETE ${E}`]: problem(403, 'forbidden') });
    renderApp(<EventDetailPage eventId={ID} />);
    await userEvent.click(await screen.findByRole('button', { name: 'Supprimer' }));
    await userEvent.click(screen.getByRole('button', { name: /Confirmer/ }));
    expect(await screen.findByRole('alert')).toBeInTheDocument();
  });
});
