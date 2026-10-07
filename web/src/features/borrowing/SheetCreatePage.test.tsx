import { fireEvent, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { getBorrowingContext } from '../../lib/borrowingContext';
import { Permissions } from '../../lib/permissions';
import { mockApi, page, problem, renderApp } from '../../test/app';
import { mockBarcodeDetector, mockCamera, removeCamera } from '../../test/camera';
import { member, sites } from '../../test/fixtures';
import { routerMock } from '../../test/routerMock';
import { item, person, sheet } from '../../test/stockFixtures';
import { SheetCreatePage } from './SheetCreatePage';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

beforeEach(() => {
  removeCamera();
});

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
  routerMock.navigate.mockClear();
  sessionStorage.clear();
});

const I = '/v1/inventory';
const B = '/v1/borrowing';
const perms = [
  Permissions.borrowingRead,
  Permissions.borrowingCreate,
  Permissions.membersRead,
  Permissions.personManage,
];

describe('SheetCreatePage', () => {
  it('creates a draft without items on a chosen site', async () => {
    const api = mockApi({
      'GET /v1/authz/settings/sites': page(sites),
      [`POST ${B}/sheets`]: sheet({ id: 's8', lines: [] }),
    });
    renderApp(<SheetCreatePage />, { permissions: perms });
    await userEvent.click(
      screen.getByRole('button', { name: 'Emprunter en mon nom (Ada Lovelace)' }),
    );
    expect(screen.getByRole('button', { name: 'Continuer' })).toBeDisabled();
    await screen.findByRole('option', { name: 'Lyon' });
    fireEvent.change(screen.getByLabelText('Site'), { target: { value: 'lyon' } });
    await userEvent.click(screen.getByRole('button', { name: 'Continuer' }));
    expect(screen.getByText('0 objet, site lyon.')).toBeInTheDocument();
    fireEvent.change(screen.getByLabelText('Date de retour prévue'), {
      target: { value: '2099-01-01T18:00' },
    });
    await userEvent.click(screen.getByRole('button', { name: 'Créer la fiche' }));
    await waitFor(() => expect(api.find(`POST ${B}/sheets`)).toHaveLength(1));
    expect(api.find(`POST ${B}/sheets`)[0]?.body).toMatchObject({ site_id: 'lyon', item_ids: [] });
  });

  it('creates a sheet for myself with searched and scanned items', async () => {
    mockCamera();
    mockBarcodeDetector(['https://intra.example/q/B-2XYZ0']);
    const api = mockApi({
      [`GET ${I}/items`]: page([item()]),
      [`GET ${I}/resolve/B-2XYZ0`]: item({ id: 'i2', name: 'Scie', short_code: 'B-2XYZ0' }),
      [`POST ${B}/sheets`]: sheet({ id: 's9' }),
    });
    renderApp(<SheetCreatePage />, { permissions: perms });
    expect(getBorrowingContext()).toBe('/app/emprunts/nouveau');
    await userEvent.click(
      screen.getByRole('button', { name: 'Emprunter en mon nom (Ada Lovelace)' }),
    );
    expect(screen.getByText('Emprunteur : Ada Lovelace.')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Continuer' })).toBeDisabled();

    fireEvent.change(screen.getByRole('searchbox'), { target: { value: 'perc' } });
    await userEvent.click(await screen.findByRole('button', { name: 'Ajouter' }));
    expect(screen.getByText('Perceuse ajouté.')).toBeInTheDocument();
    expect(api.find(`GET ${I}/items`)[0]?.query.get('status')).toBe('disponible');

    await userEvent.click(screen.getByRole('button', { name: 'Scanner des étiquettes' }));
    expect(await screen.findByText('Scie ajouté.', {}, { timeout: 2000 })).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Terminer le scan' }));
    expect(screen.getByRole('heading', { name: '2 objets sur la fiche' })).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Retirer Scie' }));

    await userEvent.click(screen.getByRole('button', { name: 'Continuer' }));
    expect(screen.getByText('1 objet, site paris.')).toBeInTheDocument();
    fireEvent.change(screen.getByLabelText('Date de retour prévue'), {
      target: { value: '2099-01-01T18:00' },
    });
    await userEvent.type(screen.getByLabelText('Motif (facultatif)'), 'Projet robot');
    await userEvent.click(screen.getByRole('button', { name: 'Créer la fiche' }));
    await waitFor(() =>
      expect(routerMock.navigate).toHaveBeenCalledWith({
        to: '/app/emprunts/$sheetId',
        params: { sheetId: 's9' },
      }),
    );
    expect(api.find(`POST ${B}/sheets`)[0]?.body).toEqual({
      site_id: 'paris',
      borrower: { kind: 'member', member_id: 'kc-1', display_name: 'Ada Lovelace' },
      item_ids: ['i1'],
      due_at: new Date('2099-01-01T18:00').toISOString(),
      purpose: 'Projet robot',
    });
    expect(getBorrowingContext()).toBeUndefined();
    expect(sessionStorage.getItem('atl-borrowing-draft')).toBeNull();
  });

  it('keeps the draft, adds items scanned through /q and refuses unavailable or mixed items', async () => {
    mockApi({
      [`GET ${I}/items/i2`]: item({ id: 'i2', name: 'Scie', site_id: 'lyon' }),
      'GET /v1/members': page([member()]),
    });
    sessionStorage.setItem(
      'atl-borrowing-draft',
      JSON.stringify({
        step: 'items',
        items: [{ id: 'i1', name: 'Perceuse', site_id: 'paris' }],
        borrower: { kind: 'member', member_id: 'm1', display_name: 'Grace Hopper' },
      }),
    );
    const onAdded = vi.fn();
    renderApp(<SheetCreatePage added="i2" onAdded={onAdded} />, { permissions: perms });
    expect(await screen.findByText('Scie')).toBeInTheDocument();
    expect(onAdded).toHaveBeenCalledTimes(1);
    expect(screen.getByText('Les objets doivent tous être sur le même site.')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Continuer' })).toBeDisabled();
    expect(screen.getByText(/ne lit pas les QR codes en direct/)).toBeInTheDocument();

    await userEvent.click(screen.getAllByRole('button', { name: 'Modifier' })[0] as HTMLElement);
    await userEvent.click(screen.getByLabelText('Un autre membre'));
    fireEvent.change(screen.getByRole('searchbox'), { target: { value: 'gra' } });
    await userEvent.click(await screen.findByRole('button', { name: 'Choisir' }));
    expect(screen.getByText('Emprunteur : Grace Hopper.')).toBeInTheDocument();

    await userEvent.click(screen.getByRole('button', { name: 'Abandonner cet emprunt' }));
    expect(routerMock.navigate).toHaveBeenCalledWith({ to: '/app/emprunts' });
    expect(sessionStorage.getItem('atl-borrowing-draft')).toBeNull();
  });

  it('picks an existing external person and reports creation errors', async () => {
    mockApi({
      [`GET ${B}/persons`]: page([person()]),
      [`GET ${I}/items`]: page([item()]),
      [`POST ${B}/sheets`]: problem(409, 'items_unavailable'),
    });
    renderApp(<SheetCreatePage />, { permissions: perms });
    await userEvent.click(screen.getByLabelText(/Une personne externe/));
    fireEvent.change(screen.getAllByRole('searchbox')[0] as HTMLElement, {
      target: { value: 'dupont' },
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Choisir' }));
    expect(screen.getByText('Emprunteur : Jean Dupont.')).toBeInTheDocument();
    fireEvent.change(screen.getByRole('searchbox'), { target: { value: 'perc' } });
    await userEvent.click(await screen.findByRole('button', { name: 'Ajouter' }));
    await userEvent.click(screen.getByRole('button', { name: 'Continuer' }));
    fireEvent.change(screen.getByLabelText('Date de retour prévue'), {
      target: { value: '2000-01-01T18:00' },
    });
    expect(screen.getByRole('button', { name: 'Créer la fiche' })).toBeDisabled();
    fireEvent.change(screen.getByLabelText('Date de retour prévue'), {
      target: { value: '2099-01-01T18:00' },
    });
    await userEvent.click(screen.getByRole('button', { name: 'Créer la fiche' }));
    expect(await screen.findByText(/ne sont pas disponibles/)).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Retour' }));
    expect(screen.getByRole('button', { name: 'Continuer' })).toBeEnabled();
  });
});
