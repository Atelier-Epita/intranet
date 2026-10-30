import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, page, problem, renderApp } from '../../test/app';
import { occurrence } from '../../test/eventFixtures';
import { notification } from '../../test/notificationFixtures';
import { project } from '../../test/projectFixtures';
import { item, sheet } from '../../test/stockFixtures';
import { DashboardPage } from './DashboardPage';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

afterEach(() => vi.unstubAllGlobals());

const ALL = [
  Permissions.eventsRead,
  Permissions.eventsCreate,
  Permissions.borrowingRead,
  Permissions.borrowingCreate,
  Permissions.borrowingApprove,
  Permissions.inventoryRead,
  Permissions.issueReport,
  Permissions.projectsRead,
  Permissions.projectsCreate,
  Permissions.invoiceRead,
  Permissions.purchaseApprove,
  Permissions.expenseSubmit,
];

function region(name: string) {
  return screen.findByRole('region', { name: new RegExp(name) });
}

describe('DashboardPage', () => {
  it('shows every permitted widget with its data', async () => {
    const api = mockApi({
      'GET /v1/events/occurrences': page([
        occurrence({ id: 'o1', title: 'Atelier soudure', location: 'Salle A' }),
        occurrence({ id: 'o2', title: 'Réservé', busy: true, all_day: true, location: '' }),
      ]),
      'GET /v1/borrowing/sheets': (call: { query: URLSearchParams }) =>
        call.query.get('status') === 'pending_approval'
          ? page([sheet({ id: 's9' }), sheet({ id: 's10' })])
          : page([
              sheet({ id: 's1', purpose: 'Tournage', overdue: true }),
              sheet({
                id: 's2',
                purpose: '',
                due_at: new Date(Date.now() + 3600_000).toISOString(),
              }),
            ]),
      'GET /v1/finance/summary': {
        unpaid: { total_cents: 120000, count: 3, overdue_count: 1 },
        approvals: { purchases: 2, expenses: 0 },
      },
      'GET /v1/inventory/items': page([item({ id: 'i1', name: 'Filament PLA' })]),
      'GET /v1/inventory/issues': page([
        {
          id: 'is1',
          item_id: 'i2',
          title: 'Buse bouchée',
          status: 'open',
          version: 1,
          site_id: 'paris',
        },
      ]),
      'GET /v1/projects': page([project({ name: 'Robot', tags: ['ia'], status: 'in_progress' })]),
      'GET /v1/notifications': page([notification({ title: 'Nouvelle fiche' })]),
    });
    renderApp(<DashboardPage />, { permissions: ALL });

    expect(
      screen.getByRole('heading', { level: 1, name: 'Bonjour Ada Lovelace' }),
    ).toBeInTheDocument();
    expect(screen.getByRole('heading', { level: 2, name: 'À suivre maintenant' })).toBeInTheDocument();
    expect(screen.getByRole('heading', { level: 2, name: "Vie de l'Atelier" })).toBeInTheDocument();
    const quick = screen.getByRole('navigation', { name: 'Actions rapides' });
    expect(within(quick).getAllByRole('link')).toHaveLength(5);

    const events = await region('Événements à venir');
    expect(
      await within(events).findByRole('link', { name: 'Atelier soudure' }),
    ).toBeInTheDocument();
    expect(within(events).getByText('Réservé')).not.toHaveAttribute('href');

    const borrowings = await region('Mes emprunts');
    expect(await within(borrowings).findByText('En retard')).toBeInTheDocument();
    expect(within(borrowings).getByText('Bientôt dû')).toBeInTheDocument();
    expect(within(borrowings).getByRole('link', { name: '1 objet' })).toBeInTheDocument();

    const approvals = await region('À valider');
    expect(
      await within(approvals).findByRole('link', { name: "Fiches d'emprunt" }),
    ).toBeInTheDocument();
    expect(within(approvals).getAllByText('2', { selector: 'span' })).toHaveLength(2);
    expect(within(approvals).getByRole('link', { name: 'Achats' })).toBeInTheDocument();
    expect(within(approvals).queryByText('Notes de frais')).not.toBeInTheDocument();

    const stock = await region('Inventaire');
    expect(await within(stock).findByRole('link', { name: 'Filament PLA' })).toBeInTheDocument();
    expect(within(stock).getByRole('link', { name: 'Buse bouchée' })).toBeInTheDocument();

    const projects = await region('Mes projets');
    expect(await within(projects).findByText('En cours')).toBeInTheDocument();

    const finance = await region('Finances');
    expect(await within(finance).findByText(/1\s?200,00/)).toBeInTheDocument();
    expect(within(finance).getByText('3 factures, dont 1 en retard')).toBeInTheDocument();

    const notifications = await region('Notifications non lues');
    expect(await within(notifications).findByText('Nouvelle fiche')).toBeInTheDocument();
    expect(api.find('GET /v1/notifications')[0]?.query.get('unread')).toBe('true');
    expect(api.find('GET /v1/projects')[0]?.query.get('mine')).toBe('true');
  });

  it('hides what the user may not see', async () => {
    mockApi({ 'GET /v1/notifications': page([]) });
    renderApp(<DashboardPage />, { permissions: [] });
    expect(await screen.findByText('Vous êtes à jour.')).toBeInTheDocument();
    expect(screen.queryByRole('navigation', { name: 'Actions rapides' })).not.toBeInTheDocument();
    expect(screen.getAllByRole('region')).toHaveLength(2);
    expect(screen.queryByRole('heading', { name: 'À suivre maintenant' })).not.toBeInTheDocument();
  });

  it('loads widgets independently and retries failures', async () => {
    const user = userEvent.setup();
    let fail = true;
    mockApi({
      'GET /v1/events/occurrences': () => (fail ? problem(503, 'service_unavailable') : page([])),
      'GET /v1/projects': page([]),
      'GET /v1/notifications': page([]),
    });
    renderApp(<DashboardPage />, {
      permissions: [Permissions.eventsRead, Permissions.projectsRead],
    });
    const events = await region('Événements à venir');
    const projects = await region('Mes projets');
    expect(
      await within(projects).findByText('Vous ne participez à aucun projet.'),
    ).toBeInTheDocument();
    fail = false;
    await user.click(await within(events).findByRole('button', { name: 'Réessayer' }));
    expect(
      await within(events).findByText('Aucun événement dans les 5 prochains jours.'),
    ).toBeInTheDocument();
  });
});
