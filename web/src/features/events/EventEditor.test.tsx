import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, page, problem } from '../../test/app';
import { calEvent, directoryRoutes } from '../../test/eventFixtures';
import { chooseOption, typeDate } from '../../test/fields';
import { sites } from '../../test/fixtures';
import { project } from '../../test/projectFixtures';
import { currentSearch, renderWithRouter } from '../../test/router';
import { item } from '../../test/stockFixtures';
import { EventModals } from './calendar/EventModals';

afterEach(() => {
  vi.unstubAllGlobals();
});

const PROJECT = '01J0000000000000000000000P';
const base = {
  'GET /v1/projects': page([project({ id: PROJECT, name: 'Robot' })]),
  'GET /v1/authz/settings/sites': page(sites),
  'GET /v1/inventory/items': page([item({ id: 'i1', name: 'Laser', short_code: 'L-1' })]),
  'GET /v1/inventory/items/i1': item({ id: 'i1', name: 'Laser', short_code: 'L-1' }),
  ...directoryRoutes(
    [{ id: 'kc-9', display_name: 'Grace Hopper' }],
    [{ id: 'r1', name: 'Bureau', scope: 'global' }],
    { [PROJECT]: [{ id: 'pr1', name: 'Équipe projet', scope: 'project', project_id: PROJECT }] },
  ),
};
// No members.member.read nor authz.role.read: the pickers use the public directories.
const all = [Permissions.eventsCreate, Permissions.inventoryRead];

function setTime(label: RegExp, value: string) {
  fireEvent.change(screen.getByLabelText(label), { target: { value } });
}

describe('EventEditor (creation)', () => {
  it('prefills the member site, a one-hour end and public visibility', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...base,
      'GET /v1/members/me': { site_ids: ['lyon'] },
      'POST /v1/events': calEvent({ id: 'E10', visibility: 'public' }),
    });
    renderWithRouter(<EventModals canCreate />, {
      url: '/app/events?modal=event-new&start=2026-10-31T23%3A30',
      permissions: all,
    });
    await screen.findByRole('dialog', { name: 'Nouvel événement' });
    await waitFor(() =>
      expect(screen.getByRole('button', { name: /Site/ })).toHaveTextContent('Lyon'),
    );
    expect(screen.getByRole('radio', { name: /^Public/ })).toBeChecked();
    expect(screen.getByLabelText(/^Fin : heure/)).toHaveValue('00:30');
    await user.type(screen.getByRole('textbox', { name: 'Titre' }), 'Atelier de nuit');
    await user.click(screen.getByRole('button', { name: "Créer l'événement" }));
    await waitFor(() => expect(api.find('POST /v1/events')).toHaveLength(1));
    expect(api.find('POST /v1/events')[0]?.body).toMatchObject({
      site_id: 'lyon',
      visibility: 'public',
      starts_at: '2026-10-31T23:30:00+01:00',
      ends_at: '2026-11-01T00:30:00+01:00',
    });
  });

  it('validates then creates a private event with invitees, items and recurrence', async () => {
    const user = userEvent.setup();
    const api = mockApi({ ...base, 'POST /v1/events': calEvent({ id: 'E9' }) });
    const { router } = renderWithRouter(<EventModals canCreate />, {
      url: '/app/events?modal=event-new',
      permissions: all,
    });
    const dialog = await screen.findByRole('dialog', { name: 'Nouvel événement' });
    await user.click(within(dialog).getByRole('button', { name: "Créer l'événement" }));
    expect(screen.getAllByText('Ce champ est obligatoire.').length).toBeGreaterThan(2);
    expect(screen.getByText('Le formulaire contient des erreurs.')).toBeInTheDocument();

    await user.type(screen.getByRole('textbox', { name: 'Titre' }), 'Réunion bureau');
    await typeDate(user, 'Début', '2026-10-08');
    setTime(/^Début : heure/, '18:00');
    await typeDate(user, 'Fin', '2026-10-08');
    setTime(/^Fin : heure/, '20:00');
    await chooseOption(user, 'Site', 'Paris');
    await user.type(screen.getByRole('textbox', { name: 'Lieu' }), 'Salle A');
    await user.type(screen.getByRole('combobox', { name: 'Projet' }), 'rob');
    await user.click(await screen.findByRole('option', { name: /Robot/ }));
    await user.click(screen.getByRole('checkbox', { name: 'Ouvert aux personnes extérieures' }));

    await user.type(screen.getByRole('combobox', { name: 'Rechercher un objet' }), 'las');
    await user.click(await screen.findByRole('option', { name: /Laser/ }));
    expect(await screen.findByRole('link', { name: /Laser/ })).toBeInTheDocument();

    await chooseOption(user, 'Répétition', 'Toutes les semaines');
    await user.click(screen.getByRole('checkbox', { name: 'jeudi' }));

    await user.click(screen.getByRole('radio', { name: /^Privé/ }));
    await user.type(screen.getByRole('combobox', { name: 'Rechercher un membre' }), 'gra');
    await user.click(await screen.findByRole('option', { name: 'Grace Hopper' }));
    expect(await screen.findByText('Grace Hopper')).toBeInTheDocument();
    await user.click(await screen.findByRole('checkbox', { name: 'Bureau' }));
    await user.click(await screen.findByRole('checkbox', { name: 'Équipe projet' }));
    await user.click(
      screen.getByRole('checkbox', { name: 'Inviter tous les détenteurs de la lecture privée' }),
    );
    await user.click(screen.getByRole('checkbox', { name: /Afficher comme réservé/ }));

    await user.click(screen.getByRole('button', { name: "Créer l'événement" }));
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
    // The creation modal turns into the details of the new event.
    await waitFor(() => expect(currentSearch(router)).toBe('?modal=event&id=E9'));
  }, 60_000);

  it('prefills a clicked day, hides private fields when public and shows server errors', async () => {
    const user = userEvent.setup();
    mockApi({
      ...base,
      'POST /v1/events': problem(422, 'validation_failed', { fields: { starts_at: 'datetime' } }),
    });
    renderWithRouter(<EventModals canCreate />, {
      url: '/app/events?modal=event-new&start=2026-10-10',
      permissions: [Permissions.eventsCreate],
      lang: 'en',
    });
    await screen.findByRole('dialog', { name: 'New event' });
    expect(screen.queryByRole('combobox', { name: 'Search an item' })).not.toBeInTheDocument();
    expect(screen.getByRole('radio', { name: /^Public/ })).toBeChecked();
    expect(screen.getByRole('switch', { name: 'All day' })).toBeChecked();
    await user.click(screen.getByRole('radio', { name: /^Public/ }));
    expect(screen.queryByRole('combobox', { name: 'Search a member' })).not.toBeInTheDocument();
    await user.type(screen.getByRole('textbox', { name: 'Title' }), 'Portes ouvertes');
    await chooseOption(user, 'Site', 'Paris');
    await user.click(screen.getByRole('button', { name: 'Create event' }));
    expect(await screen.findByText('Invalid date.')).toBeInTheDocument();
    expect(screen.getByText('Fix the highlighted fields and try again.')).toBeInTheDocument();
  });

  it('does not render the creation modal without the create permission', async () => {
    mockApi(base);
    renderWithRouter(<EventModals canCreate={false} />, { url: '/app/events?modal=event-new' });
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
  });
});

describe('EventEditor (edition)', () => {
  it('loads the event, keeps unknown invitees and patches it', async () => {
    const user = userEvent.setup();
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
    const { router } = renderWithRouter(<EventModals canCreate />, {
      url: `/app/events?modal=event-edit&id=${event.id}`,
      permissions: all,
    });
    expect(await screen.findByDisplayValue('Atelier soudure')).toBeInTheDocument();
    expect(await screen.findByText('Grace Hopper')).toBeInTheDocument();
    await user.click(screen.getByRole('checkbox', { name: 'gone' }));
    await chooseOption(user, 'Répétition', 'Aucune');
    await user.click(await screen.findByRole('button', { name: "Retirer l'objet" }));
    await user.click(screen.getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find(`PATCH /v1/events/${event.id}`)).toHaveLength(1));
    expect(api.find(`PATCH /v1/events/${event.id}`)[0]?.body).toMatchObject({
      item_ids: [],
      recurrence: { rrule: '' },
      invitees: { user_ids: ['kc-9'], role_ids: [] },
      description: 'Apportez vos lunettes',
      version: 2,
    });
    await waitFor(() => expect(currentSearch(router)).toBe(''));
  });

  it('reloads the latest version on a conflict', async () => {
    const user = userEvent.setup();
    let current = calEvent();
    const api = mockApi({
      ...base,
      [`GET /v1/events/${current.id}`]: () => current,
      [`PATCH /v1/events/${current.id}`]: () => {
        current = calEvent({ version: 3, title: 'Titre modifié ailleurs' });
        return problem(409, 'version_conflict');
      },
    });
    const { router } = renderWithRouter(<EventModals canCreate />, {
      url: `/app/events?modal=event-edit&id=${current.id}`,
      permissions: all,
      lang: 'en',
    });
    expect(await screen.findByDisplayValue('Atelier soudure')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Save' }));
    expect(await screen.findByDisplayValue('Titre modifié ailleurs')).toBeInTheDocument();
    expect(screen.getByRole('alert')).toHaveTextContent(/latest version has just been reloaded/);
    expect(api.find(`PATCH /v1/events/${current.id}`)[0]?.body).toMatchObject({ version: 2 });
    expect(currentSearch(router)).toContain('modal=event-edit');
  });

  it('refuses to edit a busy event', async () => {
    const event = calEvent({ busy: true });
    mockApi({ ...base, [`GET /v1/events/${event.id}`]: event });
    renderWithRouter(<EventModals canCreate />, {
      url: `/app/events?modal=event-edit&id=${event.id}`,
    });
    expect(await screen.findByText(/autorisation|droits|permission/i)).toBeInTheDocument();
  });
});
