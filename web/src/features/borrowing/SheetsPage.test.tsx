import { fireEvent, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { setAdminMode } from '../../api/adminMode';
import { Permissions } from '../../lib/permissions';
import { mockApi, page, renderApp } from '../../test/app';
import { sites } from '../../test/fixtures';
import { sheet, stubObjectUrls } from '../../test/stockFixtures';
import { defaultDue, isoToLocal, localToIso, openLines, statusClass } from './queries';
import { SheetsPage } from './SheetsPage';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

afterEach(() => {
  setAdminMode(false);
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

const B = '/v1/borrowing';

describe('borrowing helpers', () => {
  it('formats due dates, badges and open lines', () => {
    expect(defaultDue(new Date(2026, 9, 7, 9, 0))).toBe('2026-10-14T18:00');
    expect(localToIso('nope')).toBeUndefined();
    expect(isoToLocal(localToIso('2026-10-14T18:00') ?? '')).toBe('2026-10-14T18:00');
    expect(statusClass({ status: 'en_cours', overdue: true })).toContain('danger');
    expect(statusClass({ status: 'en_attente_validation', overdue: false })).toContain('accent');
    expect(statusClass({ status: 'rendu', overdue: false })).toBe('badge');
    const s = sheet({
      lines: [
        { item_id: 'a', name: 'A', returned_at: '2026-10-08T00:00:00Z' },
        { item_id: 'b', name: 'B' },
      ],
    });
    expect(openLines(s).map((l) => l.item_id)).toEqual(['b']);
  });
});

describe('SheetsPage', () => {
  it('shows my sheets first and switches scope and filters', async () => {
    const api = mockApi({
      'GET /v1/authz/settings/sites': page(sites),
      [`GET ${B}/sheets`]: (c: { query: URLSearchParams }) =>
        c.query.get('mine')
          ? page([sheet({ status: 'en_cours', overdue: true })], 'n2')
          : page([
              sheet({
                id: 's2',
                status: 'en_attente_validation',
                borrower: { kind: 'external', display_name: 'Jean Dupont' },
              }),
            ]),
    });
    renderApp(<SheetsPage />, {
      permissions: [
        Permissions.borrowingRead,
        Permissions.borrowingCreate,
        Permissions.borrowingApprove,
        Permissions.personManage,
      ],
    });
    expect(await screen.findByRole('link', { name: 'Ada Lovelace' })).toBeInTheDocument();
    expect(screen.getByText('En retard')).toBeInTheDocument();
    expect(screen.getByText(/1 objet · retour le/)).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Nouvel emprunt' })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Personnes externes' })).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Exporter (CSV)' })).not.toBeInTheDocument();

    await userEvent.click(screen.getByRole('button', { name: 'À valider' }));
    expect(await screen.findByRole('link', { name: 'Jean Dupont' })).toBeInTheDocument();
    expect(api.find(`GET ${B}/sheets`).at(-1)?.query.get('status')).toBe('en_attente_validation');
    expect(screen.queryByLabelText('Statut')).not.toBeInTheDocument();

    await userEvent.click(screen.getByRole('button', { name: 'Tous' }));
    fireEvent.change(screen.getByLabelText('Statut'), { target: { value: 'rendu' } });
    await screen.findByRole('option', { name: 'Lyon' });
    fireEvent.change(screen.getByLabelText('Site'), { target: { value: 'lyon' } });
    await userEvent.click(screen.getByLabelText('En retard uniquement'));
    fireEvent.change(screen.getByRole('searchbox'), { target: { value: 'dup' } });
    await waitFor(() => {
      const q = api.find(`GET ${B}/sheets`).at(-1)?.query;
      expect(Object.fromEntries(q ?? [])).toEqual({
        status: 'rendu',
        site: 'lyon',
        overdue: 'true',
        q: 'dup',
        limit: '25',
      });
    });
  });

  it('exports in admin mode and shows the empty state', async () => {
    stubObjectUrls();
    setAdminMode(true);
    const click = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {});
    mockApi({
      [`GET ${B}/sheets`]: page([]),
      [`GET ${B}/sheets/export.csv`]: () => new Response('id'),
    });
    renderApp(<SheetsPage />, {
      permissions: [Permissions.borrowingRead, Permissions.borrowingReadAll],
    });
    expect(
      await screen.findByText('Aucune fiche ne correspond à ces critères.'),
    ).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'À valider' })).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Exporter (CSV)' }));
    await waitFor(() => expect(click).toHaveBeenCalled());
  });
});
