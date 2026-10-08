import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { type AppRenderOptions, mockApi, noContent, page, problem } from '../../test/app';
import { calEvent, directoryRoutes } from '../../test/eventFixtures';
import { sites } from '../../test/fixtures';
import { project } from '../../test/projectFixtures';
import { currentSearch, renderWithRouter } from '../../test/router';
import { item } from '../../test/stockFixtures';
import { EventModals } from './calendar/EventModals';

afterEach(() => {
  vi.unstubAllGlobals();
});

const ID = calEvent().id;
const E = `/v1/events/${ID}`;
const AT = '2026-10-15T18:00:00+02:00';
const PROJECT = '01J0000000000000000000000P';
const recurring = calEvent({
  created_by: 'kc-2',
  project_id: PROJECT,
  item_ids: ['i1'],
  external_guests_allowed: true,
  invitees: { user_ids: ['kc-3'], role_ids: ['r1'], project_role_ids: ['pr1'] },
  invite_read_private_holders: true,
  show_as_busy: true,
  recurrence: { rrule: 'FREQ=WEEKLY;BYDAY=TH', exdates: ['2026-10-01T18:00:00+02:00'] },
});
const base = {
  'GET /v1/authz/settings/sites': page(sites),
  ...directoryRoutes(
    [{ id: 'kc-2', display_name: 'Grace Hopper' }],
    [{ id: 'r1', name: 'Bureau', scope: 'global' }],
  ),
  'GET /v1/inventory/items/i1': item({ name: 'Fer à souder' }),
  [`GET /v1/projects/${PROJECT}`]: project({ id: PROJECT, name: 'Robot danseur' }),
};

function open(query: string, options: AppRenderOptions = {}) {
  return renderWithRouter(<EventModals canCreate />, {
    url: `/app/events?modal=event&id=${ID}${query}`,
    ...options,
  });
}

describe('EventDetailsModal', () => {
  it('shows details, opens the edition and removes a single occurrence', async () => {
    const user = userEvent.setup();
    const api = mockApi({ ...base, [`GET ${E}`]: recurring, [`PATCH ${E}`]: recurring });
    const { router } = open(`&at=${encodeURIComponent(AT)}`, {
      permissions: [Permissions.eventsUpdate, Permissions.inventoryRead, Permissions.projectsRead],
    });
    const dialog = await screen.findByRole('dialog', { name: 'Atelier soudure' });
    expect(within(dialog).getByText(/occurrence du/)).toBeInTheDocument();
    expect(screen.getByText('Toutes les semaines le jeudi')).toBeInTheDocument();
    expect(screen.getByText('(1 exception)')).toBeInTheDocument();
    expect(await screen.findByText('Grace Hopper')).toBeInTheDocument();
    expect(await screen.findByText('Bureau')).toBeInTheDocument();
    expect(await screen.findByText('Fer à souder')).toBeInTheDocument();
    expect(await screen.findByRole('link', { name: 'Robot danseur' })).toBeInTheDocument();
    expect(screen.getByText('kc-3')).toBeInTheDocument();
    expect(screen.getByText('pr1')).toBeInTheDocument();
    expect(screen.getByText('Oui')).toBeInTheDocument();
    expect(screen.getByText('Afficher comme réservé')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Supprimer la série' })).not.toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Supprimer cette occurrence' }));
    await user.click(await screen.findByRole('button', { name: 'Confirmer' }));
    await waitFor(() => expect(api.find(`PATCH ${E}`)).toHaveLength(1));
    expect(api.find(`PATCH ${E}`)[0]?.body).toEqual({
      version: 2,
      recurrence: {
        rrule: 'FREQ=WEEKLY;BYDAY=TH',
        exdates: ['2026-10-01T18:00:00+02:00', AT],
      },
    });

    await user.click(screen.getByRole('button', { name: 'Modifier' }));
    await waitFor(() => expect(currentSearch(router)).toBe(`?modal=event-edit&id=${ID}`));
    expect(await screen.findByRole('dialog', { name: "Modifier l'événement" })).toBeInTheDocument();
  });

  it('lets the creator delete a single event', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...base,
      [`GET ${E}`]: calEvent({
        all_day: true,
        starts_at: '2026-10-08T00:00:00+02:00',
        ends_at: '2026-10-09T00:00:00+02:00',
      }),
      [`DELETE ${E}`]: noContent(),
    });
    const { router } = open('', { lang: 'en' });
    expect(await screen.findByText(/Oct 8, 2026/)).toBeInTheDocument();
    expect(screen.getByText('No invitees.')).toBeInTheDocument();
    expect(screen.getByText('Ada Lovelace')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Delete' }));
    const confirm = await screen.findByRole('dialog', { name: 'Delete event' });
    await user.click(within(confirm).getByRole('button', { name: 'Delete' }));
    await waitFor(() => expect(api.find(`DELETE ${E}`)).toHaveLength(1));
    expect(api.find(`DELETE ${E}`)[0]?.query.get('version')).toBe('2');
    await waitFor(() => expect(currentSearch(router)).toBe(''));
  });

  it('shows busy events redacted, without actions', async () => {
    mockApi({
      ...base,
      [`GET ${E}`]: calEvent({ busy: true, title: 'Réservé', created_by: '', item_ids: ['i1'] }),
    });
    open('', { permissions: [Permissions.eventsUpdate] });
    expect(await screen.findByRole('dialog', { name: 'Réservé' })).toBeInTheDocument();
    expect(screen.getByText(/détails de cet événement privé/)).toBeInTheDocument();
    expect(screen.queryByText('Apportez vos lunettes')).not.toBeInTheDocument();
    expect(screen.getByText('i1')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Modifier' })).not.toBeInTheDocument();
  });

  it('reports a missing event', async () => {
    mockApi({ [`GET ${E}`]: problem(404, 'not_found') });
    open('');
    expect(await screen.findByRole('alert')).toHaveTextContent(/introuvable|n'existe/i);
  });

  it('reloads the event when an occurrence exclusion hits a stale version', async () => {
    const user = userEvent.setup();
    let version = 2;
    const api = mockApi({
      ...base,
      [`GET ${E}`]: () => ({ ...recurring, version }),
      [`PATCH ${E}`]: () => {
        version = 3;
        return problem(409, 'version_conflict');
      },
    });
    open(`&at=${encodeURIComponent(AT)}`, { permissions: [Permissions.eventsUpdate] });
    await user.click(await screen.findByRole('button', { name: 'Supprimer cette occurrence' }));
    await user.click(await screen.findByRole('button', { name: 'Confirmer' }));
    expect(await screen.findByText(/dernière version vient d'être rechargée/)).toBeInTheDocument();
    await waitFor(() => expect(api.find(`GET ${E}`).length).toBeGreaterThan(1));
    // The retry sends the reloaded version.
    await user.click(screen.getByRole('button', { name: 'Supprimer cette occurrence' }));
    await user.click(await screen.findByRole('button', { name: 'Confirmer' }));
    await waitFor(() => expect(api.find(`PATCH ${E}`)).toHaveLength(2));
    expect(api.find(`PATCH ${E}`)[1]?.body).toMatchObject({ version: 3 });
  });

  it('shows the delete error', async () => {
    const user = userEvent.setup();
    mockApi({ ...base, [`GET ${E}`]: calEvent(), [`DELETE ${E}`]: problem(403, 'forbidden') });
    open('');
    await user.click(await screen.findByRole('button', { name: 'Supprimer' }));
    const confirm = await screen.findByRole('dialog', { name: "Supprimer l'événement" });
    await user.click(within(confirm).getByRole('button', { name: 'Supprimer' }));
    expect(await screen.findByRole('alert')).toBeInTheDocument();
  });
});
