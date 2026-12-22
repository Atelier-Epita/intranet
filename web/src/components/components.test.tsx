import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it } from 'vitest';
import type { PublicEvent } from '../api/types';
import { renderWithI18n } from '../test/render';
import { EventList, groupByDay } from './EventList';
import { Logo } from './Logo';
import { matchesQuery, NarrowSearch } from './NarrowSearch';
import { Spoiler } from './Spoiler';

const event = (
  id: string,
  starts: string,
  ends: string,
  extra: Partial<PublicEvent> = {},
): PublicEvent => ({
  id,
  title: `Event ${id}`,
  description: '',
  starts_at: starts,
  ends_at: ends,
  all_day: false,
  site_id: 's1',
  location: '',
  external_guests_allowed: false,
  ...extra,
});

describe('NarrowSearch', () => {
  function Harness() {
    const [q, setQ] = useState('');
    const items = ['Perceuse', 'Scie sauteuse', 'Imprimante'].filter((i) => matchesQuery(i, q));
    return (
      <>
        <NarrowSearch value={q} onChange={setQ} count={items.length} />
        <ul>
          {items.map((i) => (
            <li key={i}>{i}</li>
          ))}
        </ul>
      </>
    );
  }

  it('filters the list in place without a menu', async () => {
    renderWithI18n(<Harness />);
    await userEvent.type(screen.getByRole('searchbox', { name: 'Filtrer la liste' }), 'scie');
    expect(screen.getAllByRole('listitem')).toHaveLength(1);
    expect(screen.getByText('1 résultat')).toBeInTheDocument();
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument();
  });

  it('matches case and accent insensitively', () => {
    expect(matchesQuery('Événement', 'evene')).toBe(true);
    expect(matchesQuery('Vélo', 'VEL')).toBe(true);
    expect(matchesQuery('Vélo', 'moto')).toBe(false);
  });
});

describe('Spoiler', () => {
  it('hides the value until revealed', async () => {
    renderWithI18n(<Spoiler label="Clé API">secret-123</Spoiler>);
    expect(screen.queryByText('secret-123')).not.toBeInTheDocument();
    const button = screen.getByRole('button', { name: 'Afficher Clé API' });
    expect(button).toHaveAttribute('aria-expanded', 'false');
    await userEvent.click(button);
    expect(screen.getByText('secret-123')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Masquer Clé API' }));
    expect(screen.queryByText('secret-123')).not.toBeInTheDocument();
  });
});

describe('EventList', () => {
  const days = ['2026-10-06', '2026-10-07', '2026-10-08'];

  it('treats the end as exclusive', () => {
    const groups = groupByDay(
      [event('d', '2026-10-05T22:00:00Z', '2026-10-06T22:00:00Z', { all_day: true })],
      days,
    );
    expect(groups.get('2026-10-06')?.map((e) => e.id)).toEqual(['d']);
    expect(groups.get('2026-10-07')).toEqual([]);
  });

  it('groups events by local day, including multi-day events', () => {
    const groups = groupByDay(
      [
        event('a', '2026-10-06T08:00:00Z', '2026-10-06T10:00:00Z'),
        event('b', '2026-10-06T22:30:00Z', '2026-10-07T23:00:00Z'),
      ],
      days,
    );
    expect(groups.get('2026-10-06')?.map((e) => e.id)).toEqual(['a']);
    expect(groups.get('2026-10-07')?.map((e) => e.id)).toEqual(['b']);
    expect(groups.get('2026-10-08')?.map((e) => e.id)).toEqual(['b']);
  });

  it('renders events and empty days', () => {
    renderWithI18n(
      <EventList
        today="2026-10-06"
        days={days}
        events={[
          event('a', '2026-10-06T08:00:00Z', '2026-10-06T10:00:00Z', {
            location: 'Atelier KB',
            external_guests_allowed: true,
          }),
          event('c', '2026-10-06T22:00:00Z', '2026-10-07T22:00:00Z', { all_day: true }),
        ]}
      />,
    );
    expect(screen.getByText('Event a')).toBeInTheDocument();
    expect(screen.getByText('10:00 – 12:00')).toBeInTheDocument();
    expect(screen.getByText('Toute la journée')).toBeInTheDocument();
    expect(screen.getByText('Ouvert aux personnes extérieures')).toBeInTheDocument();
    expect(screen.getByText("Aujourd'hui")).toBeInTheDocument();
    expect(screen.getByText('Aucun événement')).toBeInTheDocument();
  });

  it('shows busy slots as reserved with the site and location only', () => {
    const at = ['2026-10-08T07:00:00Z', '2026-10-08T09:00:00Z'] as const;
    const extra = { site_id: 'paris', location: 'Découpe laser', external_guests_allowed: true };
    renderWithI18n(
      <EventList
        events={[
          { ...event('a', ...at, extra), title: 'Réservé', busy: true },
          { ...event('b', ...at, extra), title: 'Portes ouvertes' },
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

describe('misc', () => {
  it('renders the logo as an image only when titled', () => {
    const { rerender } = renderWithI18n(<Logo title="L'Atelier" />);
    expect(screen.getByRole('img', { name: "L'Atelier" })).toBeInTheDocument();
    rerender(<Logo />);
    expect(screen.queryByRole('img')).not.toBeInTheDocument();
  });
});
