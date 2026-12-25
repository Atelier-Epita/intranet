import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { getBorrowingContext } from '../../lib/borrowingContext';
import { Permissions } from '../../lib/permissions';
import { page, problem } from '../../test/app';
import { imageFile, removeCamera } from '../../test/camera';
import { currentSearch, renderWithRouter } from '../../test/router';
import { sheetApi } from '../../test/sheetApi';
import { item, sheet } from '../../test/stockFixtures';
import { SheetModal } from './SheetModal';

beforeEach(() => {
  removeCamera();
  vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue(null);
});

const B = '/v1/borrowing';

function open(permissions: string[] = [Permissions.borrowingRead], extra = '') {
  return renderWithRouter(<SheetModal />, {
    url: `/app/borrowing?panel=sheet&id=s1${extra}`,
    permissions,
  });
}

const goTo = (user: ReturnType<typeof userEvent.setup>, name: RegExp) =>
  user.click(within(screen.getByRole('navigation')).getByRole('button', { name }));

describe('SheetModal draft', () => {
  it('adds checkout photos, accepts detected items and has the sheet signed', async () => {
    const user = userEvent.setup();
    const api = sheetApi(sheet());
    open();
    const panel = await screen.findByRole('dialog', { name: 'Emprunt de Ada Lovelace' });
    const photos = await within(panel).findByRole('region', { name: 'Photos de sortie' });
    expect(getBorrowingContext()).toBe('/app/borrowing?panel=sheet&id=s1');
    await user.upload(within(photos).getByLabelText('Choisir une photo'), imageFile());
    expect(await within(photos).findByText('Codes inconnus : ZZ-0000')).toBeInTheDocument();
    const upload = api.find('POST /v1/files')[0]?.body as FormData;
    expect(upload.get('owner')).toBe('atl:borrowing:paris:sheet/s1');
    expect(upload.get('purpose')).toBe('checkout');
    await waitFor(() =>
      expect(api.find(`PATCH ${B}/sheets/s1`)[0]?.body).toEqual({ checkout_photo_ids: ['f1'] }),
    );
    expect(within(photos).getByText('Sur la fiche')).toBeInTheDocument();
    await user.click(within(photos).getByRole('button', { name: 'Ajouter' }));
    await waitFor(() =>
      expect(api.find(`PATCH ${B}/sheets/s1`)[1]?.body).toEqual({ item_ids: ['i1', 'i2'] }),
    );
    await user.click(
      await within(photos).findByRole('button', { name: 'Retirer Photo de sortie n° 1' }),
    );
    await waitFor(() =>
      expect(api.find(`PATCH ${B}/sheets/s1`)[2]?.body).toEqual({ checkout_photo_ids: [] }),
    );

    await user.click(within(panel).getByRole('button', { name: 'Continuer' }));
    expect(within(panel).getByRole('region', { name: '2 objets' })).toBeInTheDocument();
    await user.click(within(panel).getByRole('button', { name: 'Faire signer la fiche' }));
    await waitFor(() => expect(api.find(`POST ${B}/sheets/s1/submit`)).toHaveLength(1));
    const signing = await within(panel).findByRole('region', { name: "Signature de l'emprunteur" });
    const frame = await within(signing).findByTitle("Signature de la fiche d'emprunt");
    expect(frame.getAttribute('src')).toMatch(/^https:\/\/sign\.test\/embed\/sign\/tok#/);

    await user.click(within(signing).getByRole('tab', { name: 'Sur un téléphone' }));
    expect(
      within(signing).getByRole('img', { name: 'QR code du lien de signature' }),
    ).toHaveAttribute('src', 'data:image/png;base64,iVBORw0KGgo=');
    expect(
      within(signing).getByRole('link', { name: 'Ouvrir la page de signature' }),
    ).toHaveAttribute('href', 'https://sign.test/sign/tok');

    // The embedded page reports the signature: the sheet is refreshed at once.
    window.dispatchEvent(
      new MessageEvent('message', {
        origin: 'https://evil.test',
        data: { action: 'document-completed' },
      }),
    );
    window.dispatchEvent(
      new MessageEvent('message', {
        origin: 'https://sign.test',
        data: { action: 'document-completed' },
      }),
    );
    expect(await within(panel).findByRole('region', { name: 'Validation' })).toBeInTheDocument();
    expect(api.find(`POST ${B}/sheets/s1/signing/refresh`)).toHaveLength(1);
    expect(
      within(panel).getByText('Signée électroniquement par Ada et envoyée en validation'),
    ).toBeInTheDocument();
    expect(within(panel).getByRole('button', { name: 'Fiche signée (PDF)' })).toBeInTheDocument();
    expect(
      within(panel).getByRole('button', { name: 'Certificat de signature' }),
    ).toBeInTheDocument();
    expect(within(panel).getByText(/En attente d'un membre habilité/)).toBeInTheDocument();
  });

  it('does not let the creator sign for another member', async () => {
    sheetApi(
      sheet({ status: 'awaiting_signature', signing: { requested_at: '2026-10-07T08:55:00Z' } }),
      { [`GET ${B}/sheets/s1/signing`]: problem(403, 'forbidden') },
    );
    open();
    const signing = await screen.findByRole('region', { name: "Signature de l'emprunteur" });
    expect(await within(signing).findByText(/signe depuis son propre compte/)).toBeInTheDocument();
    expect(within(signing).queryByRole('alert')).not.toBeInTheDocument();
    expect(within(signing).getByRole('button', { name: 'Modifier la fiche' })).toBeInTheDocument();
  });

  it('withdraws a signature request to edit the sheet', async () => {
    const user = userEvent.setup();
    const api = sheetApi(
      sheet({ status: 'awaiting_signature', signing: { requested_at: '2026-10-07T08:55:00Z' } }),
    );
    open();
    const signing = await screen.findByRole('region', { name: "Signature de l'emprunteur" });
    await user.click(within(signing).getByRole('button', { name: 'Modifier la fiche' }));
    const confirm = await screen.findByRole('dialog', { name: 'Modifier la fiche' });
    await user.click(within(confirm).getByRole('button', { name: 'Modifier la fiche' }));
    expect(await screen.findByRole('navigation', { name: 'Étapes, Objets' })).toBeInTheDocument();
    expect(api.find(`DELETE ${B}/sheets/s1/signing`)).toHaveLength(1);
  });

  it('comes back to the items when the sheet has none to sign', async () => {
    const user = userEvent.setup();
    const api = sheetApi(sheet({ lines: [] }), { 'GET /v1/inventory/items': page([]) });
    open();
    expect(await screen.findByRole('navigation', { name: 'Étapes, Objets' })).toBeInTheDocument();
    expect(screen.queryByText(/au moins un objet/)).not.toBeInTheDocument();
    await goTo(user, /Signature/);
    await user.click(screen.getByRole('button', { name: 'Faire signer la fiche' }));
    expect(await screen.findByRole('alert')).toHaveTextContent(/au moins un objet/);
    expect(screen.getByRole('navigation', { name: 'Étapes, Objets' })).toBeInTheDocument();
    expect(api.find(`POST ${B}/sheets/s1/submit`)).toHaveLength(0);
  });

  it('shows the reason when the signature request fails', async () => {
    const user = userEvent.setup();
    sheetApi(sheet(), { [`POST ${B}/sheets/s1/submit`]: problem(409, 'items_unavailable') });
    open();
    await screen.findByRole('dialog', { name: 'Emprunt de Ada Lovelace' });
    await goTo(user, /Signature/);
    await user.click(screen.getByRole('button', { name: 'Faire signer la fiche' }));
    expect(await screen.findByText(/ne sont pas disponibles/)).toBeInTheDocument();
  });

  it('edits items and due date, adds scanned items and cancels', async () => {
    const user = userEvent.setup();
    const api = sheetApi(sheet(), {
      'GET /v1/inventory/items/i2': item({ id: 'i2', name: 'Scie' }),
    });
    const { router } = open([Permissions.borrowingRead], '&add=i2');
    await waitFor(() =>
      expect(api.find(`PATCH ${B}/sheets/s1`)[0]?.body).toEqual({ item_ids: ['i1', 'i2'] }),
    );
    await waitFor(() => expect(currentSearch(router)).toBe('?panel=sheet&id=s1'));
    const items = screen.getByRole('dialog');
    await user.click(await within(items).findByRole('button', { name: 'Retirer Scie' }));
    await waitFor(() =>
      expect(api.find(`PATCH ${B}/sheets/s1`)[1]?.body).toEqual({ item_ids: ['i1'] }),
    );
    await user.click(await within(items).findByRole('button', { name: 'Retirer Perceuse' }));
    await waitFor(() =>
      expect(api.find(`PATCH ${B}/sheets/s1`)[2]?.body).toEqual({ item_ids: [] }),
    );

    await user.click(within(items).getByRole('button', { name: 'Continuer' }));
    const due = within(items).getByLabelText(/^Date de retour prévue/);
    fireEvent.change(due, { target: { value: '2000-01-01T10:00' } });
    expect(within(items).getByRole('button', { name: 'Continuer' })).toBeDisabled();
    fireEvent.change(due, { target: { value: '2099-02-01T10:00' } });
    await user.type(within(items).getByRole('textbox', { name: 'Motif (facultatif)' }), 'Expo');
    // Changes are saved when the step is left.
    await user.click(within(items).getByRole('button', { name: 'Continuer' }));
    await waitFor(() =>
      expect(api.find(`PATCH ${B}/sheets/s1`)[3]?.body).toEqual({
        due_at: new Date('2099-02-01T10:00').toISOString(),
        purpose: 'Expo',
      }),
    );
    await user.click(screen.getByRole('button', { name: 'Annuler la fiche' }));
    const confirm = await screen.findByRole('dialog', { name: 'Annuler la fiche' });
    await user.click(within(confirm).getByRole('button', { name: 'Annuler la fiche' }));
    expect(await screen.findByText('Fiche annulée')).toBeInTheDocument();
  });
});

describe('SheetModal approval', () => {
  it('lets a member approve their own sheet', async () => {
    const user = userEvent.setup();
    sheetApi(sheet({ status: 'pending_approval', checkout_photo_ids: ['f1'] }));
    open([Permissions.borrowingRead, Permissions.borrowingApprove]);
    await user.click(await screen.findByRole('button', { name: 'Valider ma propre fiche' }));
    expect(await screen.findByText('Sortie validée')).toBeInTheDocument();
    expect(await screen.findByRole('img', { name: 'Photo de sortie n° 1' })).toBeInTheDocument();
    expect(screen.getByRole('region', { name: 'Retour des objets' })).toBeInTheDocument();
  });

  it('links external borrowers and shows approval errors', async () => {
    const user = userEvent.setup();
    sheetApi(
      sheet({
        status: 'pending_approval',
        borrower: { kind: 'external', person_id: 'p1', display_name: 'Jean' },
      }),
      { [`POST ${B}/sheets/s1/approve`]: problem(409, 'items_unavailable') },
    );
    open([Permissions.borrowingRead, Permissions.borrowingApprove]);
    expect(await screen.findByRole('link', { name: 'Jean' })).toHaveAttribute(
      'href',
      '/app/borrowing/people?panel=person&id=p1',
    );
    await user.click(screen.getByRole('button', { name: 'Valider la sortie' }));
    expect(await screen.findByText(/ne sont pas disponibles/)).toBeInTheDocument();
  });
});
