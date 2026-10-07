import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderWithI18n } from '../test/render';
import { CalendarSubscribe } from './CalendarSubscribe';
import { EventList } from './EventList';

const base = {
  id: 'e1',
  title: 'Réservé',
  starts_at: '2026-10-08T09:00:00+02:00',
  ends_at: '2026-10-08T11:00:00+02:00',
  all_day: false,
  site_id: 'paris',
  location: 'Découpe laser',
  external_guests_allowed: true,
};

describe('EventList busy slots', () => {
  it('shows busy slots as reserved with the site and location only', () => {
    renderWithI18n(
      <EventList
        events={[
          { ...base, busy: true },
          { ...base, id: 'e2', title: 'Portes ouvertes' },
        ]}
        days={['2026-10-08']}
        today="2026-10-08"
        siteName={(id) => (id === 'paris' ? 'Paris' : undefined)}
        renderExtra={() => <span>extra</span>}
      />,
      'en',
    );
    expect(screen.getByText('Reserved')).toBeInTheDocument();
    expect(screen.getByText('Portes ouvertes')).toBeInTheDocument();
    expect(screen.getAllByText('Paris · Découpe laser')).toHaveLength(2);
    // Badges and extras are only shown for visible events.
    expect(screen.getAllByText('Open to external guests')).toHaveLength(1);
    expect(screen.getAllByText('extra')).toHaveLength(1);
  });
});

describe('CalendarSubscribe', () => {
  it('shows the feed URL and instructions', async () => {
    renderWithI18n(<CalendarSubscribe url="https://x/v1/public/calendar.ics" />);
    expect(screen.getByLabelText('Adresse du flux ICS')).toHaveValue(
      'https://x/v1/public/calendar.ics',
    );
    await userEvent.click(screen.getByText("Comment s'abonner ?"));
    expect(screen.getByText('Thunderbird')).toBeInTheDocument();
    expect(screen.getByText('Apple Calendrier')).toBeInTheDocument();
  });

  it('can hide the URL', () => {
    renderWithI18n(<CalendarSubscribe url="secret" hideUrl />);
    expect(screen.queryByLabelText('Adresse du flux ICS')).not.toBeInTheDocument();
  });
});
