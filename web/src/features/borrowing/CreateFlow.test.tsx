import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it } from 'vitest';
import { getBorrowingContext } from '../../lib/borrowingContext';
import { Permissions } from '../../lib/permissions';
import { mockApi, page, problem } from '../../test/app';
import { mockBarcodeDetector, mockCamera, removeCamera } from '../../test/camera';
import { member, sites } from '../../test/fixtures';
import { currentSearch, renderWithRouter } from '../../test/router';
import { item, person, sheet } from '../../test/stockFixtures';
import { chooseOption, pickAsync } from '../../test/ui';
import { SheetModal } from './SheetModal';

beforeEach(() => {
  removeCamera();
});

const I = '/v1/inventory';
const B = '/v1/borrowing';
const perms = [
  Permissions.borrowingRead,
  Permissions.borrowingCreate,
  Permissions.membersRead,
  Permissions.personManage,
];

function open(url = '/app/borrowing?modal=sheet-new') {
  return renderWithRouter(<SheetModal />, { url, permissions: perms });
}

const due = () => screen.getByLabelText(/^Date de retour prévue/);

/** Types in the item search and waits for the debounced request, so stale results are gone. */
async function searchItems(api: ReturnType<typeof mockApi>, dialog: HTMLElement, term: string) {
  fireEvent.change(within(dialog).getByRole('searchbox'), { target: { value: term } });
  await waitFor(() =>
    expect(api.find(`GET ${I}/items`).some((c) => c.query.get('q') === term)).toBe(true),
  );
}

describe('Loan creation', () => {
  it('creates a draft without items on a chosen site', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      'GET /v1/authz/settings/sites': page(sites),
      [`POST ${B}/sheets`]: sheet({ id: 's8', lines: [] }),
    });
    const { router } = open();
    const dialog = await screen.findByRole('dialog', { name: 'Nouvel emprunt' });
    expect(getBorrowingContext()).toBe('/app/borrowing?modal=sheet-new');
    await user.click(
      within(dialog).getByRole('button', { name: 'Emprunter en mon nom (Ada Lovelace)' }),
    );
    expect(within(dialog).getByRole('button', { name: 'Continuer' })).toBeDisabled();
    await chooseOption(user, 'Site', 'Lyon', dialog);
    await user.click(within(dialog).getByRole('button', { name: 'Continuer' }));
    expect(within(dialog).getByText('0 objet, site lyon.')).toBeInTheDocument();
    fireEvent.change(due(), { target: { value: '2099-01-01T18:00' } });
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer et continuer' }));
    await waitFor(() => expect(currentSearch(router)).toBe('?panel=sheet&id=s8'));
    expect(api.find(`POST ${B}/sheets`)[0]?.body).toMatchObject({ site_id: 'lyon', item_ids: [] });
    // Labels scanned from now on go to the saved sheet.
    expect(getBorrowingContext()).toBe('/app/borrowing?panel=sheet&id=s8');
  });

  it('creates a sheet for myself with searched and scanned items', async () => {
    const user = userEvent.setup();
    mockCamera();
    mockBarcodeDetector(['https://intra.example/q/B-2XYZ0']);
    const api = mockApi({
      [`GET ${I}/items`]: page([item()]),
      [`GET ${I}/resolve/B-2XYZ0`]: item({ id: 'i2', name: 'Scie', short_code: 'B-2XYZ0' }),
      [`POST ${B}/sheets`]: sheet({ id: 's9' }),
    });
    open();
    const dialog = await screen.findByRole('dialog', { name: 'Nouvel emprunt' });
    await user.click(
      within(dialog).getByRole('button', { name: 'Emprunter en mon nom (Ada Lovelace)' }),
    );
    expect(within(dialog).getByText('Emprunteur : Ada Lovelace.')).toBeInTheDocument();
    await searchItems(api, dialog, 'perc');
    await user.click(await within(dialog).findByRole('button', { name: 'Ajouter' }));
    expect(within(dialog).getByText('Perceuse ajouté.')).toBeInTheDocument();
    expect(api.find(`GET ${I}/items`)[0]?.query.get('status')).toBe('available');
    await user.click(within(dialog).getByRole('button', { name: 'Scanner des étiquettes' }));
    expect(
      await within(dialog).findByText('Scie ajouté.', {}, { timeout: 2000 }),
    ).toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', { name: 'Terminer le scan' }));
    expect(
      within(dialog).getByRole('heading', { name: '2 objets sur la fiche' }),
    ).toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', { name: 'Retirer Scie' }));
    await user.click(within(dialog).getByRole('button', { name: 'Continuer' }));
    expect(within(dialog).getByText('1 objet, site paris.')).toBeInTheDocument();
    fireEvent.change(due(), { target: { value: '2099-01-01T18:00' } });
    await user.type(
      within(dialog).getByRole('textbox', { name: 'Motif (facultatif)' }),
      'Projet robot',
    );
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer et continuer' }));
    await waitFor(() => expect(api.find(`POST ${B}/sheets`)).toHaveLength(1));
    expect(api.find(`POST ${B}/sheets`)[0]?.body).toEqual({
      site_id: 'paris',
      borrower: { kind: 'member', member_id: 'kc-1' },
      item_ids: ['i1'],
      due_at: new Date('2099-01-01T18:00').toISOString(),
      purpose: 'Projet robot',
    });
    await waitFor(() => expect(sessionStorage.getItem('atl-borrowing-draft')).toBeNull());
  });

  it('keeps the draft, adds items scanned through /q and refuses mixed sites', async () => {
    const user = userEvent.setup();
    mockApi({
      [`GET ${I}/items/i2`]: item({ id: 'i2', name: 'Scie', site_id: 'lyon' }),
      'GET /v1/members': page([member()]),
    });
    sessionStorage.setItem(
      'atl-borrowing-draft',
      JSON.stringify({
        user: 'kc-1',
        at: Date.now(),
        step: 'items',
        items: [{ id: 'i1', name: 'Perceuse', site_id: 'paris' }],
        borrower: { kind: 'member', member_id: 'm1', display_name: 'Ada Lovelace' },
      }),
    );
    const { router } = open('/app/borrowing?modal=sheet-new&add=i2');
    const dialog = await screen.findByRole('dialog', { name: 'Nouvel emprunt' });
    expect(await within(dialog).findByText('Scie')).toBeInTheDocument();
    await waitFor(() => expect(currentSearch(router)).toBe('?modal=sheet-new'));
    expect(
      within(dialog).getByText('Les objets doivent tous être sur le même site.'),
    ).toBeInTheDocument();
    expect(within(dialog).getByRole('button', { name: 'Continuer' })).toBeDisabled();
    expect(within(dialog).getByText(/ne lit pas les QR codes en direct/)).toBeInTheDocument();

    await user.click(within(dialog).getByRole('button', { name: 'Changer' }));
    await user.click(within(dialog).getByRole('radio', { name: 'Un autre membre' }));
    await pickAsync(user, 'Rechercher un membre', 'gra', /Grace Hopper/);
    expect(within(dialog).getByText('Emprunteur : Grace Hopper.')).toBeInTheDocument();

    await user.click(within(dialog).getByRole('button', { name: 'Abandonner cet emprunt' }));
    await waitFor(() => expect(currentSearch(router)).toBe(''));
    expect(sessionStorage.getItem('atl-borrowing-draft')).toBeNull();
  });

  it('goes on to the photos and the signature in the same window', async () => {
    const user = userEvent.setup();
    const draft = sheet({ id: 's9' });
    mockApi({
      [`GET ${I}/items`]: page([item()]),
      [`GET ${I}/items/i1`]: item(),
      [`POST ${B}/sheets`]: draft,
      [`GET ${B}/sheets/s9`]: draft,
    });
    const { router } = open('/app/borrowing?modal=sheet-new&add=i1');
    const dialog = await screen.findByRole('dialog', { name: 'Nouvel emprunt' });
    await user.click(within(dialog).getByRole('button', { name: /^Emprunter en mon nom/ }));
    await user.click(await within(dialog).findByRole('button', { name: 'Continuer' }));
    // A completed step can be opened again from the progress bar.
    await user.click(within(dialog).getByRole('button', { name: /Objets/ }));
    await user.click(within(dialog).getByRole('button', { name: 'Continuer' }));
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer et continuer' }));

    expect(await within(dialog).findByRole('region', { name: 'Photos de sortie' })).toBeVisible();
    expect(currentSearch(router)).toBe('?panel=sheet&id=s9');
    expect(screen.getByRole('dialog', { name: 'Nouvel emprunt' })).toBe(dialog);
    expect(within(dialog).getByRole('navigation', { name: 'Étapes, Photos' })).toHaveFocus();
    await user.click(within(dialog).getByRole('button', { name: 'Continuer' }));
    expect(within(dialog).getByRole('button', { name: 'Faire signer la fiche' })).toBeEnabled();
    await user.click(within(dialog).getByRole('button', { name: 'Fermer' }));
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    expect(currentSearch(router)).toBe('');
  });

  it('picks an existing external person and reports creation errors', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      [`GET ${B}/persons`]: page([person()]),
      [`GET ${I}/items`]: page([item()]),
      [`POST ${B}/sheets`]: problem(409, 'items_unavailable'),
    });
    open();
    const dialog = await screen.findByRole('dialog', { name: 'Nouvel emprunt' });
    await user.click(within(dialog).getByRole('radio', { name: /Une personne externe/ }));
    expect(
      within(dialog).getByRole('button', { name: 'Enregistrer une nouvelle personne' }),
    ).toBeInTheDocument();
    await pickAsync(user, 'Rechercher une personne externe', 'dup', /Jean Dupont/);
    expect(within(dialog).getByText('Emprunteur : Jean Dupont.')).toBeInTheDocument();
    await searchItems(api, dialog, 'perc');
    await user.click(await within(dialog).findByRole('button', { name: 'Ajouter' }));
    await user.click(within(dialog).getByRole('button', { name: 'Continuer' }));
    fireEvent.change(due(), { target: { value: '2000-01-01T18:00' } });
    expect(within(dialog).getByRole('button', { name: 'Enregistrer et continuer' })).toBeDisabled();
    fireEvent.change(due(), { target: { value: '2099-01-01T18:00' } });
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer et continuer' }));
    expect(await within(dialog).findByText(/ne sont pas disponibles/)).toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', { name: 'Retour' }));
    expect(within(dialog).getByRole('button', { name: 'Continuer' })).toBeEnabled();
  });
});
