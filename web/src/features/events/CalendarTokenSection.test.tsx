import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { mockApi, noContent, problem, renderApp } from '../../test/app';
import { CalendarTokenSection } from './CalendarTokenSection';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

afterEach(() => {
  vi.unstubAllGlobals();
});

const T = '/v1/events/me/calendar-token';
const issued = {
  token: 'x'.repeat(43),
  url: `https://api.example.org/v1/public/calendar/${'x'.repeat(43)}.ics`,
  created_at: '2026-10-07T10:00:00Z',
};

describe('CalendarTokenSection', () => {
  it('creates a feed, shows the URL once, then revokes it', async () => {
    const api = mockApi({
      [`GET ${T}`]: problem(404, 'not_found'),
      [`POST ${T}`]: issued,
      [`DELETE ${T}`]: noContent(),
    });
    renderApp(<CalendarTokenSection />);
    expect(await screen.findByText('Aucun flux personnel.')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Créer mon flux' }));
    expect(await screen.findByText(/ne sera plus jamais affichée/)).toBeInTheDocument();
    expect(screen.getByText(/Flux actif depuis/)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: "Copier l'adresse" })).toBeInTheDocument();
    expect(screen.getByText('Google Agenda')).toBeInTheDocument();

    await userEvent.click(screen.getByRole('button', { name: 'Révoquer' }));
    await userEvent.click(await screen.findByRole('button', { name: 'Confirmer' }));
    expect(await screen.findByText('Aucun flux personnel.')).toBeInTheDocument();
    expect(screen.queryByText(/ne sera plus jamais affichée/)).not.toBeInTheDocument();
    expect(api.find(`DELETE ${T}`)).toHaveLength(1);
  });

  it('rotates an existing feed and reports errors', async () => {
    const api = mockApi({
      [`GET ${T}`]: { created_at: '2026-10-01T10:00:00Z' },
      [`POST ${T}`]: problem(403, 'forbidden'),
    });
    renderApp(<CalendarTokenSection />, { lang: 'en' });
    expect(await screen.findByText(/Feed active since/)).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Regenerate address' }));
    await userEvent.click(await screen.findByRole('button', { name: 'Confirm' }));
    expect(await screen.findByRole('alert')).toBeInTheDocument();
    expect(api.find(`POST ${T}`)).toHaveLength(1);
  });

  it('shows load errors', async () => {
    mockApi({ [`GET ${T}`]: problem(500, 'boom') });
    renderApp(<CalendarTokenSection withHeading={false} />);
    expect(await screen.findByRole('alert')).toBeInTheDocument();
    expect(screen.queryByRole('heading')).not.toBeInTheDocument();
  });
});
