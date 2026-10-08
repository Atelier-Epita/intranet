import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, page } from '../../test/app';
import { calEvent, occurrence } from '../../test/eventFixtures';
import { sites } from '../../test/fixtures';
import { project } from '../../test/projectFixtures';
import { currentSearch, renderWithRouter } from '../../test/router';
import { sxMock } from '../../test/scheduleXMock';
import { PlanningPage, type PlanningSearch } from './PlanningPage';
import { eventIdOf, weekStart } from './queries';

vi.mock('@schedule-x/react', async () =>
  (await import('../../test/scheduleXMock')).mockScheduleXModule(),
);

afterEach(() => {
  vi.unstubAllGlobals();
  sxMock.events = [];
});

const ID = '01J0000000000000000000000A';
const routes = {
  'GET /v1/projects': page([project({ id: 'P1', name: 'Robot' })]),
  'GET /v1/authz/settings/sites': page(sites),
  'GET /v1/events/occurrences': page([
    occurrence({ title: 'Atelier soudure', recurring: true }),
    occurrence({ id: 'busy', title: 'x', busy: true }),
  ]),
  [`GET /v1/events/${ID}`]: calEvent(),
};

function renderPlanning(search: PlanningSearch, permissions: string[], url = '/app/events') {
  const onSearch = vi.fn();
  const view = renderWithRouter(<PlanningPage search={search} onSearch={onSearch} />, {
    url,
    permissions,
  });
  return { ...view, onSearch };
}

describe('PlanningPage', () => {
  it('loads the visible range into the calendar and opens events in a modal', async () => {
    const user = userEvent.setup();
    const api = mockApi(routes);
    const { router } = renderPlanning({ site: 'paris', view: 'month' }, [Permissions.eventsRead]);
    await user.click(await screen.findByRole('button', { name: 'sx-render' }));
    await waitFor(() => expect(api.find('GET /v1/events/occurrences')).toHaveLength(1));
    const q = api.find('GET /v1/events/occurrences')[0]?.query;
    expect(q?.get('from')).toBe('2026-10-04T22:00:00Z');
    expect(q?.get('site')).toBe('paris');
    expect(sxMock.config?.defaultView).toBe('month-grid');
    expect(sxMock.config?.locale).toBe('fr-FR');
    expect(sxMock.config?.timezone).toBe('Europe/Paris');

    await user.click(screen.getByRole('button', { name: 'sx-render' }));
    // Busy occurrences are titled "Réservé" and do not open anything.
    await user.click(await screen.findByRole('button', { name: 'Réservé' }));
    expect(currentSearch(router)).toBe('');
    await user.click(screen.getByRole('button', { name: 'Atelier soudure' }));
    const dialog = await screen.findByRole('dialog', { name: 'Événement' });
    expect(
      await screen.findByRole('link', { name: "Ouvrir la fiche de l'événement" }),
    ).toBeInTheDocument();
    expect(currentSearch(router)).toContain('modal=event');
    expect(dialog).toBeInTheDocument();
    // No create rights: neither the button nor slot clicks create anything.
    expect(screen.queryByRole('button', { name: /Nouvel événement/ })).not.toBeInTheDocument();
  });

  it('creates from the button and from a clicked slot, prefilled', async () => {
    const user = userEvent.setup();
    mockApi(routes);
    const { router } = renderPlanning({}, [Permissions.eventsRead, Permissions.eventsCreate]);
    await user.click(await screen.findByRole('button', { name: 'sx-slot' }));
    expect(await screen.findByRole('dialog', { name: 'Nouvel événement' })).toBeInTheDocument();
    expect(currentSearch(router)).toBe(
      '?modal=event-new&start=2026-10-08T14%3A00&end=2026-10-08T15%3A00',
    );
    await user.click(screen.getByRole('button', { name: 'Fermer' }));
    await waitFor(() => expect(currentSearch(router)).toBe(''));

    await user.click(screen.getByRole('button', { name: 'sx-day' }));
    await waitFor(() => expect(currentSearch(router)).toContain('start=2026-10-09'));
    await user.click(await screen.findByRole('button', { name: 'Fermer' }));
    await user.click(screen.getByRole('button', { name: /Nouvel événement/ }));
    await waitFor(() => expect(currentSearch(router)).toBe('?modal=event-new'));
  });

  it('keeps the filters and reloads on range updates', async () => {
    const user = userEvent.setup();
    const api = mockApi(routes);
    const { onSearch } = renderPlanning({ mine: true }, [Permissions.eventsRead]);
    await user.click(await screen.findByRole('button', { name: 'sx-range' }));
    await waitFor(() =>
      expect(api.find('GET /v1/events/occurrences')[0]?.query.get('mine')).toBe('true'),
    );
    await user.click(screen.getByLabelText('Mes événements'));
    expect(onSearch).toHaveBeenLastCalledWith(expect.objectContaining({ mine: undefined }));
  });

  it('computes helpers', () => {
    expect(weekStart('2026-10-08')).toBe('2026-10-05');
    expect(weekStart('2026-10-11')).toBe('2026-10-05');
    expect(eventIdOf('E1:1700000000')).toBe('E1');
    expect(eventIdOf('E1')).toBe('E1');
  });
});
