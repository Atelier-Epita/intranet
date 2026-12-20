import { screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import type { PublicEventDetail } from '../api/types';
import { renderWithI18n } from '../test/render';
import { EventPage } from './EventPage';

vi.mock('@tanstack/react-router', async () => ({
  ...(await import('../test/routerMock')).mockRouterModule(),
  getRouteApi: () => ({
    useLoaderData: () => ({ settings: { sites: [{ id: 'kb', name: 'Kremlin-Bicêtre' }] } }),
  }),
}));

const event: PublicEventDetail = {
  id: 'e1',
  title: 'Atelier soudure',
  description: 'Apprenez à souder.',
  site_id: 'kb',
  location: 'Salle 2',
  all_day: false,
  external_guests_allowed: true,
  recurring: true,
  next: { starts_at: '2027-01-09T13:00:00Z', ends_at: '2027-01-09T17:00:00Z' },
};

describe('EventPage', () => {
  it('shows the next occurrence, place and description', () => {
    renderWithI18n(<EventPage event={event} />);
    expect(screen.getByRole('heading', { level: 1, name: 'Atelier soudure' })).toBeInTheDocument();
    expect(screen.getByText('Prochaine date')).toBeInTheDocument();
    expect(screen.getByText('samedi 9 janvier 2027, 14:00 – 18:00')).toBeInTheDocument();
    expect(screen.getByText('Kremlin-Bicêtre · Salle 2')).toBeInTheDocument();
    expect(screen.getByText('Apprenez à souder.')).toBeInTheDocument();
    expect(screen.getAllByRole('link', { name: 'Tous les événements' })[0]).toHaveAttribute(
      'href',
      '/events',
    );
  });

  it('marks a past event as ended', () => {
    renderWithI18n(<EventPage event={{ ...event, next: null, recurring: false }} />);
    expect(screen.getByText('Terminé')).toBeInTheDocument();
    expect(screen.getByText('Cet événement est passé.')).toBeInTheDocument();
    expect(screen.getByText('Date')).toBeInTheDocument();
  });
});
