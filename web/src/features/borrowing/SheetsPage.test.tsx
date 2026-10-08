import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { setAdminMode } from '../../api/adminMode';
import { Permissions } from '../../lib/permissions';
import { mockApi, page, problem } from '../../test/app';
import { sites } from '../../test/fixtures';
import { currentSearch, renderWithRouter } from '../../test/router';
import { sheet, stubObjectUrls } from '../../test/stockFixtures';
import { chooseOption } from '../../test/ui';
import { SheetsPage } from './SheetsPage';

afterEach(() => {
  setAdminMode(false);
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

const B = '/v1/borrowing';
const perms = [
  Permissions.borrowingRead,
  Permissions.borrowingCreate,
  Permissions.borrowingApprove,
  Permissions.borrowingReadAll,
  Permissions.personManage,
];

describe('SheetsPage', () => {
  it('shows my sheets first, switches scope and filters', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      'GET /v1/authz/settings/sites': page(sites),
      [`GET ${B}/sheets`]: page([
        sheet({ overdue: true, status: 'checked_out' }),
        sheet({
          id: 's2',
          status: 'pending_approval',
          borrower: { kind: 'external', display_name: 'Jean' },
        }),
      ]),
    });
    renderWithRouter(<SheetsPage />, { url: '/app/borrowing', permissions: perms });
    const table = await screen.findByRole('grid', { name: 'Emprunts' });
    expect(await within(table).findByText('En retard')).toBeInTheDocument();
    expect(within(table).getByText('En attente de validation')).toBeInTheDocument();
    expect(api.find(`GET ${B}/sheets`)[0]?.query.get('mine')).toBe('true');

    await user.click(screen.getByRole('tab', { name: 'À valider' }));
    await waitFor(() =>
      expect(api.find(`GET ${B}/sheets`).at(-1)?.query.get('status')).toBe('pending_approval'),
    );
    expect(screen.queryByRole('button', { name: /Statut$/ })).not.toBeInTheDocument();
    await user.click(screen.getByRole('tab', { name: 'Tous' }));
    await chooseOption(user, 'Statut', 'Rendu');
    await chooseOption(user, 'Site', 'Lyon');
    await user.click(screen.getByRole('checkbox', { name: 'En retard uniquement' }));
    fireEvent.change(screen.getByRole('searchbox'), { target: { value: 'ada' } });
    await waitFor(() =>
      expect(Object.fromEntries(api.find(`GET ${B}/sheets`).at(-1)?.query ?? [])).toMatchObject({
        status: 'returned',
        site: 'lyon',
        overdue: 'true',
        q: 'ada',
      }),
    );
    expect(api.find(`GET ${B}/sheets`).at(-1)?.query.get('mine')).toBeNull();
    expect(screen.queryByRole('button', { name: 'Exporter (CSV)' })).not.toBeInTheDocument();
  });

  it('exports in admin mode, shows the empty state and opens the overlays', async () => {
    const user = userEvent.setup();
    setAdminMode(true);
    stubObjectUrls();
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {});
    let fail = false;
    const api = mockApi({
      'GET /v1/authz/settings/sites': page(sites),
      [`GET ${B}/sheets`]: page([]),
      [`GET ${B}/sheets/export.csv`]: () =>
        fail ? problem(413, 'export_too_large') : new Response('a', { status: 200 }),
    });
    const { router } = renderWithRouter(<SheetsPage />, {
      url: '/app/borrowing',
      permissions: perms,
    });
    expect(
      await screen.findByText('Aucune fiche ne correspond à ces critères.'),
    ).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Exporter (CSV)' }));
    await waitFor(() => expect(api.find(`GET ${B}/sheets/export.csv`)).toHaveLength(1));
    fail = true;
    await user.click(screen.getByRole('button', { name: 'Exporter (CSV)' }));
    await waitFor(() => expect(api.find(`GET ${B}/sheets/export.csv`)).toHaveLength(2));
    expect(screen.getByRole('link', { name: 'Personnes externes' })).toHaveAttribute(
      'href',
      '/app/borrowing/people',
    );
    await user.click(screen.getByRole('button', { name: 'Nouvel emprunt' }));
    expect(await screen.findByRole('dialog', { name: 'Nouvel emprunt' })).toBeInTheDocument();
    expect(currentSearch(router)).toBe('?modal=sheet-new');
  });

  it('opens a sheet in the slide-out from its row', async () => {
    const user = userEvent.setup();
    mockApi({
      'GET /v1/authz/settings/sites': page(sites),
      [`GET ${B}/sheets`]: page([
        sheet({ status: 'returned', returned_at: '2026-10-08T10:00:00Z' }),
      ]),
      [`GET ${B}/sheets/s1`]: sheet({ status: 'returned', returned_at: '2026-10-08T10:00:00Z' }),
    });
    const { router } = renderWithRouter(<SheetsPage />, {
      url: '/app/borrowing',
      permissions: [Permissions.borrowingRead],
    });
    expect(screen.queryByRole('button', { name: 'Nouvel emprunt' })).not.toBeInTheDocument();
    await user.click(await screen.findByRole('rowheader', { name: /Ada Lovelace/ }));
    const panel = await screen.findByRole('dialog', { name: 'Emprunt de Ada Lovelace' });
    expect(await within(panel).findByText('Tous les objets sont rendus')).toBeInTheDocument();
    expect(currentSearch(router)).toBe('?panel=sheet&id=s1');
  });
});
