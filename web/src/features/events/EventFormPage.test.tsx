import { fireEvent, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, page, problem, renderApp } from '../../test/app';
import { calEvent } from '../../test/eventFixtures';
import { member, sites } from '../../test/fixtures';
import { routerMock } from '../../test/routerMock';
import { item } from '../../test/stockFixtures';
import { EventCreatePage, EventEditPage } from './EventFormPage';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

afterEach(() => {
  vi.unstubAllGlobals();
  routerMock.navigate.mockClear();
});

const PROJECT = '01J0000000000000000000000P';
const role = (id: string, name: string, scope = 'global') => ({
  id,
  name,
  scope,
  system: false,
  grants: [],
});
const base = {
  'GET /v1/authz/settings/sites': page(sites),
  'GET /v1/inventory/items': page([item({ id: 'i1', name: 'Laser', short_code: 'L-1' })]),
  'GET /v1/inventory/items/i1': item({ id: 'i1', name: 'Laser', short_code: 'L-1' }),
  'GET /v1/members': page([member({ id: 'kc-9', display_name: 'Grace Hopper' })]),
  'GET /v1/members/kc-9': member({ id: 'kc-9', display_name: 'Grace Hopper' }),
  'GET /v1/authz/roles': (c: { query: URLSearchParams }) =>
    c.query.get('scope') === 'project'
      ? page([role('pr1', 'Équipe projet', 'project')])
      : page([role('r1', 'Bureau')]),
};
const all = [
  Permissions.eventsCreate,
  Permissions.inventoryRead,
  Permissions.membersRead,
  Permissions.rolesRead,
];

describe('EventCreatePage', () => {
  it('validates then creates a private event with invitees, items and recurrence', async () => {
    const api = mockApi({ ...base, 'POST /v1/events': calEvent({ id: 'E9' }) });
    renderApp(<EventCreatePage />, { permissions: all });
    await userEvent.click(screen.getByRole('button', { name: 'Nouvel événement' }));
    expect(screen.getAllByText('Ce champ est obligatoire.').length).toBeGreaterThan(2);
    expect(screen.getByText('Le formulaire contient des erreurs.')).toBeInTheDocument();

    await userEvent.type(screen.getByLabelText(/^Titre/), 'Réunion bureau');
    fireEvent.change(screen.getByLabelText(/^Début/), { target: { value: '2026-10-08T18:00' } });
    fireEvent.change(screen.getByLabelText(/^Fin$|^Fin \*/), {
      target: { value: '2026-10-08T20:00' },
    });
    await screen.findByRole('option', { name: 'Paris' });
    fireEvent.change(screen.getByLabelText(/^Site/), { target: { value: 'paris' } });
    await userEvent.type(screen.getByLabelText('Lieu'), 'Salle A');
    await userEvent.type(screen.getByLabelText(/^Projet/), PROJECT);
    await userEvent.click(screen.getByLabelText('Ouvert aux personnes extérieures'));

    await userEvent.type(screen.getByLabelText('Rechercher un objet'), 'las');
    await userEvent.click(await screen.findByRole('button', { name: 'Ajouter' }));
    expect(await screen.findByRole('link', { name: /Laser/ })).toBeInTheDocument();

    fireEvent.change(screen.getByLabelText('Répétition'), { target: { value: 'weekly' } });
    await userEvent.click(screen.getByLabelText('jeudi'));

    await userEvent.type(screen.getByLabelText('Rechercher un membre'), 'gra');
    await userEvent.click(await screen.findByLabelText(/Grace Hopper/));
    await userEvent.click(await screen.findByLabelText('Bureau'));
    await userEvent.click(await screen.findByLabelText('Équipe projet'));
    await userEvent.click(
      screen.getByLabelText('Inviter tous les détenteurs de la lecture privée'),
    );
    await userEvent.click(screen.getByLabelText(/Afficher comme réservé/));

    await userEvent.click(screen.getByRole('button', { name: 'Nouvel événement' }));
    await waitFor(() => expect(api.find('POST /v1/events')).toHaveLength(1));
    expect(api.find('POST /v1/events')[0]?.body).toEqual({
      title: 'Réunion bureau',
      starts_at: '2026-10-08T18:00:00+02:00',
      ends_at: '2026-10-08T20:00:00+02:00',
      all_day: false,
      timezone: 'Europe/Paris',
      site_id: 'paris',
      location: 'Salle A',
      item_ids: ['i1'],
      project_id: PROJECT,
      visibility: 'private',
      external_guests_allowed: true,
      recurrence: { rrule: 'FREQ=WEEKLY;BYDAY=TH', exdates: [] },
      invitees: { user_ids: ['kc-9'], role_ids: ['r1'], project_role_ids: ['pr1'] },
      invite_read_private_holders: true,
      show_as_busy: true,
    });
    expect(routerMock.navigate).toHaveBeenCalledWith({
      to: '/app/evenements/$eventId',
      params: { eventId: 'E9' },
    });
  }, 20_000);

  it('hides pickers without permissions and shows server field errors', async () => {
    mockApi({
      ...base,
      'POST /v1/events': problem(422, 'validation_failed', { fields: { starts_at: 'datetime' } }),
    });
    renderApp(<EventCreatePage />, { permissions: [Permissions.eventsCreate], lang: 'en' });
    expect(screen.queryByLabelText('Search an item')).not.toBeInTheDocument();
    expect(screen.getByText('You cannot search members.')).toBeInTheDocument();
    expect(screen.getByText('You cannot view the role list.')).toBeInTheDocument();
    await userEvent.click(screen.getByLabelText(/^Public/));
    expect(screen.queryByText('You cannot search members.')).not.toBeInTheDocument();
    await userEvent.click(screen.getByLabelText('All day'));
    await userEvent.type(screen.getByLabelText(/^Title/), 'Portes ouvertes');
    fireEvent.change(screen.getByLabelText(/^Start/), { target: { value: '2026-10-10' } });
    fireEvent.change(screen.getByLabelText(/^Last day/), { target: { value: '2026-10-11' } });
    await screen.findByRole('option', { name: 'Paris' });
    fireEvent.change(screen.getByLabelText(/^Site/), { target: { value: 'paris' } });
    await userEvent.click(screen.getByRole('button', { name: 'New event' }));
    expect(await screen.findByText('Invalid date.')).toBeInTheDocument();
  });
});

describe('EventEditPage', () => {
  it('loads the event, keeps unknown invitees and patches it', async () => {
    const event = calEvent({
      item_ids: ['i1'],
      invitees: { user_ids: ['kc-9'], role_ids: ['gone'] },
      recurrence: { rrule: 'FREQ=DAILY;COUNT=3' },
    });
    const api = mockApi({
      ...base,
      [`GET /v1/events/${event.id}`]: event,
      [`PATCH /v1/events/${event.id}`]: event,
    });
    renderApp(<EventEditPage eventId={event.id} />, { permissions: all });
    expect(await screen.findByDisplayValue('Atelier soudure')).toBeInTheDocument();
    expect(await screen.findByText('Grace Hopper')).toBeInTheDocument();
    expect(screen.getByText('gone')).toBeInTheDocument();
    await userEvent.click(screen.getByLabelText('gone'));
    fireEvent.change(screen.getByLabelText('Répétition'), { target: { value: 'none' } });
    await userEvent.click(screen.getByRole('button', { name: 'Retirer' }));
    await userEvent.click(screen.getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find(`PATCH /v1/events/${event.id}`)).toHaveLength(1));
    expect(api.find(`PATCH /v1/events/${event.id}`)[0]?.body).toMatchObject({
      item_ids: [],
      recurrence: { rrule: '' },
      invitees: { user_ids: ['kc-9'], role_ids: [] },
      description: 'Apportez vos lunettes',
      version: 2,
    });
  });

  it('reloads the latest version on a conflict', async () => {
    let current = calEvent();
    const api = mockApi({
      ...base,
      [`GET /v1/events/${current.id}`]: () => current,
      [`PATCH /v1/events/${current.id}`]: () => {
        current = calEvent({ version: 3, title: 'Titre modifié ailleurs' });
        return problem(409, 'version_conflict');
      },
    });
    renderApp(<EventEditPage eventId={current.id} />, { permissions: all, lang: 'en' });
    expect(await screen.findByDisplayValue('Atelier soudure')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(await screen.findByDisplayValue('Titre modifié ailleurs')).toBeInTheDocument();
    expect(screen.getByRole('alert')).toHaveTextContent(/latest version has just been reloaded/);
    expect(api.find(`PATCH /v1/events/${current.id}`)[0]?.body).toMatchObject({ version: 2 });
    expect(routerMock.navigate).not.toHaveBeenCalled();
  });

  it('refuses to edit a busy event', async () => {
    const event = calEvent({ busy: true });
    mockApi({ ...base, [`GET /v1/events/${event.id}`]: event });
    renderApp(<EventEditPage eventId={event.id} />);
    expect(await screen.findByText(/autorisation|droits|permission/i)).toBeInTheDocument();
  });
});
