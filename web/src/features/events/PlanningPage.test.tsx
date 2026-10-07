import { fireEvent, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, page, renderApp } from '../../test/app';
import { occurrence } from '../../test/eventFixtures';
import { sites } from '../../test/fixtures';
import { project } from '../../test/projectFixtures';
import { PlanningPage } from './PlanningPage';
import { eventIdOf, weekStart } from './queries';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

afterEach(() => {
  vi.unstubAllGlobals();
});

const routes = {
  'GET /v1/projects': page([project({ id: 'P1', name: 'Robot' })]),
  'GET /v1/authz/settings/sites': page(sites),
  'GET /v1/events/occurrences': page([
    occurrence({ title: 'Atelier soudure', visibility: 'private', recurring: true }),
    occurrence({
      id: 'busy',
      title: 'Réservé',
      busy: true,
      location: 'Découpe laser',
      starts_at: '2026-10-09T09:00:00+02:00',
      ends_at: '2026-10-09T11:00:00+02:00',
    }),
  ]),
};

describe('PlanningPage', () => {
  it('lists the agenda, greys busy slots and navigates', async () => {
    const api = mockApi(routes);
    const onSearch = vi.fn();
    renderApp(<PlanningPage search={{ from: '2026-10-08', site: 'paris' }} onSearch={onSearch} />, {
      permissions: [Permissions.eventsRead, Permissions.eventsCreate],
    });
    expect(await screen.findByRole('link', { name: 'Atelier soudure' })).toBeInTheDocument();
    expect(screen.getByText('Privé')).toBeInTheDocument();
    expect(screen.getByText('Récurrent')).toBeInTheDocument();
    expect(screen.getByText('Réservé')).toBeInTheDocument();
    expect(screen.getByText('Paris · Découpe laser')).toBeInTheDocument();
    expect(screen.getAllByRole('heading', { level: 2 })).toHaveLength(5);
    expect(screen.getByRole('link', { name: 'Nouvel événement' })).toBeInTheDocument();
    const q = api.find('GET /v1/events/occurrences')[0]?.query;
    expect(q?.get('from')).toBe('2026-10-08T00:00:00+02:00');
    expect(q?.get('to')).toBe('2026-10-13T00:00:00+02:00');
    expect(q?.get('site')).toBe('paris');

    await userEvent.click(screen.getByRole('button', { name: /Plus tard/ }));
    expect(onSearch).toHaveBeenLastCalledWith({ from: '2026-10-13', site: 'paris' });
    await userEvent.click(screen.getByRole('button', { name: /Plus tôt/ }));
    expect(onSearch).toHaveBeenLastCalledWith({ from: '2026-10-03', site: 'paris' });
    await userEvent.click(screen.getByRole('button', { name: "Aujourd'hui" }));
    expect(onSearch).toHaveBeenLastCalledWith({ from: undefined, site: 'paris' });
    await userEvent.click(screen.getByRole('button', { name: 'Semaine' }));
    expect(onSearch).toHaveBeenLastCalledWith({
      from: '2026-10-08',
      site: 'paris',
      view: 'semaine',
    });
  });

  it('applies filters and shows the week view without create rights', async () => {
    const api = mockApi(routes);
    const onSearch = vi.fn();
    renderApp(
      <PlanningPage
        search={{ view: 'semaine', from: '2026-10-08', mine: true }}
        onSearch={onSearch}
      />,
      { permissions: [Permissions.eventsRead] },
    );
    await screen.findByRole('link', { name: 'Atelier soudure' });
    expect(screen.getAllByRole('heading', { level: 2 })).toHaveLength(7);
    expect(screen.queryByRole('link', { name: 'Nouvel événement' })).not.toBeInTheDocument();
    const q = api.find('GET /v1/events/occurrences')[0]?.query;
    expect(q?.get('from')).toBe('2026-10-05T00:00:00+02:00');
    expect(q?.get('mine')).toBe('true');

    await screen.findByRole('option', { name: 'Lyon' });
    fireEvent.change(screen.getByLabelText('Site'), { target: { value: 'lyon' } });
    expect(onSearch).toHaveBeenLastCalledWith(expect.objectContaining({ site: 'lyon' }));
    await userEvent.click(screen.getByLabelText('Mes événements'));
    expect(onSearch).toHaveBeenLastCalledWith(expect.objectContaining({ mine: undefined }));
    const picker = screen.getByLabelText('Projet');
    await userEvent.type(picker, 'rob');
    await screen.findByRole('option', { name: /Robot/ }, { timeout: 4000 });
    await userEvent.keyboard('{ArrowDown}{ArrowUp}{Enter}');
    expect(onSearch).toHaveBeenLastCalledWith(expect.objectContaining({ project: 'P1' }));
    await waitFor(() => expect(api.find('GET /v1/events/occurrences').length).toBeGreaterThan(0));
  });

  it('computes helpers', () => {
    expect(weekStart('2026-10-08')).toBe('2026-10-05');
    expect(weekStart('2026-10-11')).toBe('2026-10-05');
    expect(weekStart('2026-10-05')).toBe('2026-10-05');
    expect(eventIdOf('E1:1700000000')).toBe('E1');
    expect(eventIdOf('E1')).toBe('E1');
  });
});
