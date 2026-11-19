import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import type { PublicEvent } from '../../api/types';
import { RecruitmentPage } from '../../pages/RecruitmentPage';
import { renderWithI18n } from '../../test/render';
import { EventTickets } from './EventTickets';
import { PoleSections } from './PoleSections';
import { StoolPlan } from './StoolPlan';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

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

describe('EventTickets', () => {
  it('lists public events, hides reserved slots and filters by site', async () => {
    const user = userEvent.setup();
    renderWithI18n(
      <EventTickets
        events={[event('a', 'kb'), event('b', 'sxb'), event('c', 'kb', { busy: true })]}
        sites={SITES}
        error={false}
      />,
    );
    const list = screen.getByRole('list');
    expect(within(list).getAllByRole('button')).toHaveLength(2);
    expect(screen.getByText('Kremlin-Bicêtre · Salle maker')).toBeVisible();
    expect(screen.queryByText('Event c')).toBeNull();

    await user.click(screen.getByRole('button', { name: 'Strasbourg' }));
    expect(screen.getByRole('button', { name: 'Strasbourg' })).toHaveAttribute(
      'aria-pressed',
      'true',
    );
    expect(screen.queryByText('Event a')).toBeNull();
    expect(screen.getByText('Event b')).toBeVisible();
  });

  it('opens the event details', async () => {
    const user = userEvent.setup();
    renderWithI18n(<EventTickets events={[event('a', 'kb')]} sites={SITES} error={false} />);
    await user.click(screen.getByRole('button', { name: /Event a/ }));
    expect(await screen.findByRole('dialog', { name: 'Event a' })).toBeVisible();
    expect(screen.getByText('About a')).toBeVisible();
  });

  it('shows the empty and error states, without a filter for a single site', () => {
    const { unmount } = renderWithI18n(
      <EventTickets events={[]} sites={SITES.slice(0, 1)} error={false} />,
    );
    expect(screen.getByText(/Pas de rendez-vous public/)).toBeVisible();
    expect(screen.queryByRole('group')).toBeNull();
    unmount();
    renderWithI18n(<EventTickets events={[]} sites={[]} error />);
    expect(screen.getByRole('alert')).toHaveTextContent('Impossible de charger');
  });
});

describe('site sections', () => {
  it('renders one sheet per pole linking to recruitment', () => {
    renderWithI18n(<PoleSections />);
    expect(screen.getAllByRole('heading', { level: 3 })).toHaveLength(6);
    expect(screen.getByRole('img', { name: 'Vélo' })).toBeVisible();
    expect(screen.getAllByRole('link', { name: /je rejoins l'équipe/ })[0]).toHaveAttribute(
      'href',
      '/recruitment',
    );
  });

  it('keeps the stool drawing decorative', () => {
    const { container } = renderWithI18n(<StoolPlan />);
    expect(container.querySelector('.scroll-stool')).toHaveAttribute('aria-hidden', 'true');
  });

  it('renders the recruitment page in English', () => {
    renderWithI18n(<RecruitmentPage />, 'en');
    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent("Join L'Atelier.");
    expect(screen.getByRole('link', { name: /See open sessions/ })).toHaveAttribute(
      'href',
      '/events',
    );
  });
});
