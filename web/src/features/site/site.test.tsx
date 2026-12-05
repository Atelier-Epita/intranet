import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import type { PublicEvent } from '../../api/types';
import { RecruitmentPage } from '../../pages/RecruitmentPage';
import { renderWithI18n } from '../../test/render';
import { routerMock } from '../../test/routerMock';
import { EventTimeline } from './EventTimeline';
import { NextEvent } from './NextEvent';
import { PoleOrbit } from './PoleOrbit';
import { StoolPlan } from './StoolPlan';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

const openContact = vi.hoisted(() => vi.fn());
vi.mock('../../components/overlay/useRouteOverlay', () => ({
  useRouteOverlay: () => ({ open: openContact }),
}));

const SITES = [
  { id: 'kb', name: 'Kremlin-Bicêtre', address: '14 rue Voltaire' },
  { id: 'sxb', name: 'Strasbourg', address: '5 rue Hirn' },
];

const event = (id: string, site: string, extra: Partial<PublicEvent> = {}): PublicEvent => ({
  id,
  title: `Event ${id}`,
  description: `About ${id}`,
  starts_at: '2026-10-19T16:00:00Z',
  ends_at: '2026-10-19T19:00:00Z',
  all_day: false,
  site_id: site,
  location: 'Salle maker',
  external_guests_allowed: false,
  ...extra,
});

const DAYS = ['2026-10-19', '2026-10-20'];

describe('EventTimeline', () => {
  it('lays out public events, hides reserved slots and filters by site', async () => {
    const user = userEvent.setup();
    renderWithI18n(
      <EventTimeline
        days={DAYS}
        events={[event('a', 'kb'), event('b', 'sxb'), event('c', 'kb', { busy: true })]}
        sites={SITES}
        error={false}
      />,
    );
    expect(within(screen.getByRole('list')).getAllByRole('listitem')).toHaveLength(2);
    expect(screen.getByRole('button', { name: /Event a/ })).toBeVisible();
    expect(screen.queryByText('Event c')).toBeNull();

    await user.click(screen.getByRole('button', { name: 'Strasbourg' }));
    expect(screen.queryByText('Event a')).toBeNull();
    expect(screen.getByText('Event b')).toBeVisible();
  });

  it('opens the event details', async () => {
    const user = userEvent.setup();
    renderWithI18n(
      <EventTimeline days={DAYS} events={[event('a', 'kb')]} sites={SITES} error={false} />,
    );
    await user.click(screen.getByRole('button', { name: /Event a/ }));
    expect(await screen.findByRole('dialog', { name: 'Event a' })).toBeVisible();
  });

  it('shows the empty state, and retries on error', async () => {
    const user = userEvent.setup();
    const { unmount } = renderWithI18n(
      <EventTimeline days={DAYS} events={[]} sites={[]} error={false} />,
    );
    expect(screen.getByText(/Pas de rendez-vous public/)).toBeVisible();
    unmount();
    renderWithI18n(<EventTimeline days={DAYS} events={[]} sites={[]} error />);
    expect(screen.getByRole('alert')).toHaveTextContent('Impossible de charger');
    await user.click(screen.getByRole('button', { name: 'Réessayer' }));
    expect(routerMock.invalidate).toHaveBeenCalled();
  });
});

describe('NextEvent', () => {
  it('highlights the running event, else the next one, else nothing', () => {
    const events = [event('a', 'kb')];
    const { unmount } = renderWithI18n(
      <NextEvent events={events} sites={SITES} now="2026-10-19T17:00:00Z" />,
    );
    expect(screen.getByRole('button', { name: /En ce moment.*Event a/ })).toBeVisible();
    unmount();
    const next = renderWithI18n(
      <NextEvent events={events} sites={SITES} now="2026-10-18T10:00:00Z" />,
    );
    expect(screen.getByRole('button', { name: /Prochain rendez-vous/ })).toBeVisible();
    next.unmount();
    renderWithI18n(<NextEvent events={events} sites={SITES} now="2026-10-20T10:00:00Z" />);
    expect(screen.queryByRole('button')).toBeNull();
  });
});

describe('site sections', () => {
  it('picks a pole around the logo, describes it and pauses the motion', async () => {
    const user = userEvent.setup();
    const onSelect = vi.fn();
    renderWithI18n(<PoleOrbit selected="bike" onSelect={onSelect} />);
    expect(screen.getByRole('heading', { name: 'Vélo' })).toBeVisible();
    await user.click(screen.getByRole('button', { name: 'Textile' }));
    expect(onSelect).toHaveBeenCalledWith('textile');
    await user.click(screen.getByRole('button', { name: 'Vélo' }));
    expect(onSelect).toHaveBeenLastCalledWith(null);
    await user.click(screen.getByRole('button', { name: 'Pôle suivant' }));
    expect(onSelect).toHaveBeenLastCalledWith('textile');
    await user.click(screen.getByRole('button', { name: 'Pôle précédent' }));
    expect(onSelect).toHaveBeenLastCalledWith('tech');
    await user.click(screen.getAllByRole('button', { name: /en pause/ })[0] as HTMLElement);
    expect(screen.getAllByRole('button', { name: /Relancer/ })).toHaveLength(2);
  });

  it('keeps the stool drawing decorative', () => {
    const { container } = renderWithI18n(<StoolPlan />);
    expect(container.querySelector('.scroll-stool')).toHaveAttribute('aria-hidden', 'true');
  });

  it('renders the recruitment page in English', async () => {
    renderWithI18n(<RecruitmentPage />, 'en');
    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent("Join L'Atelier.");
    expect(screen.getByRole('link', { name: /See open sessions/ })).toHaveAttribute(
      'href',
      '/events',
    );
    await userEvent.setup().click(screen.getByRole('button', { name: /Write to us/ }));
    expect(openContact).toHaveBeenCalled();
  });
});
