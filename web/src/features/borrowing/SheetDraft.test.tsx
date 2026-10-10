import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { getBorrowingContext } from '../../lib/borrowingContext';
import { Permissions } from '../../lib/permissions';
import { page, problem } from '../../test/app';
import { imageFile, removeCamera } from '../../test/camera';
import { currentSearch, renderWithRouter } from '../../test/router';
import { sheetApi } from '../../test/sheetApi';
import { item, sheet } from '../../test/stockFixtures';
import { SheetSlideout } from './SheetSlideout';

beforeEach(() => {
  removeCamera();
  vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue(null);
});

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
  sessionStorage.clear();
});

const B = '/v1/borrowing';

function open(permissions: string[] = [Permissions.borrowingRead], extra = '') {
  return renderWithRouter(<SheetSlideout />, {
    url: `/app/borrowing?panel=sheet&id=s1${extra}`,
    permissions,
  });
}

describe('SheetSlideout draft', () => {
  it('adds checkout photos, accepts detected items, signs and submits', async () => {
    const user = userEvent.setup();
    const api = sheetApi(sheet());
    open();
    const panel = await screen.findByRole('dialog', { name: 'Emprunt de Ada Lovelace' });
    const photos = await within(panel).findByRole('region', { name: 'Photos de sortie' });
    expect(getBorrowingContext()).toBe('/app/borrowing?panel=sheet&id=s1');
    await user.upload(within(photos).getByLabelText('Ajouter une photo'), imageFile());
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
    expect(await within(panel).findByRole('region', { name: '2 objets' })).toBeInTheDocument();
    await user.click(
      await within(photos).findByRole('button', { name: 'Retirer Photo de sortie n° 1' }),
    );
    await waitFor(() =>
      expect(api.find(`PATCH ${B}/sheets/s1`)[2]?.body).toEqual({ checkout_photo_ids: [] }),
    );

    const sign = within(panel).getByRole('region', { name: 'Signature et envoi' });
    const signButton = within(sign).getByRole('button', {
      name: 'Signer et envoyer en validation',
    });
    expect(signButton).toBeDisabled();
    await user.click(within(sign).getByRole('checkbox', { name: /nom tapé/ }));
    const signer = within(sign).getByRole('textbox', { name: /Nom du signataire/ });
    await user.clear(signer);
    await user.type(signer, 'Ada');
    await user.click(signButton);
    expect(await within(panel).findByRole('region', { name: 'Validation' })).toBeInTheDocument();
    expect(api.find(`POST ${B}/sheets/s1/submit`)[0]?.body).toEqual({
      signature_file_id: 'sig',
      signer_name: 'Ada',
    });
    expect(getBorrowingContext()).toBeUndefined();
    expect(within(panel).getByText('Signée par Ada et envoyée en validation')).toBeInTheDocument();
    expect(await within(panel).findByRole('img', { name: 'Signature de Ada' })).toBeInTheDocument();
    expect(within(panel).getByText(/En attente d'un membre habilité/)).toBeInTheDocument();
  });

  it('shows the missing items error returned on submit next to the items', async () => {
    const user = userEvent.setup();
    const api = sheetApi(sheet({ lines: [] }), {
      'GET /v1/inventory/items': page([]),
      'POST /v1/files': { id: 'sig' },
      [`POST ${B}/sheets/s1/submit`]: problem(422, 'validation_failed', {
        fields: { item_ids: 'required' },
      }),
    });
    open();
    const items = await screen.findByRole('region', { name: 'Objets' });
    expect(within(items).getByText(/au moins un objet/)).not.toHaveAttribute('role');
    const sign = screen.getByRole('region', { name: 'Signature et envoi' });
    await user.click(within(sign).getByRole('checkbox', { name: /nom tapé/ }));
    await user.type(within(sign).getByRole('textbox', { name: /Nom du signataire/ }), 'Ada');
    await user.click(within(sign).getByRole('button', { name: 'Signer et envoyer en validation' }));
    await waitFor(() => expect(api.find(`POST ${B}/sheets/s1/submit`)).toHaveLength(1));
    expect(await within(items).findByRole('alert')).toHaveTextContent(/au moins un objet/);
    expect(within(sign).getByRole('alert')).toHaveTextContent(/au moins un objet/);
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
    const items = screen.getByRole('region', { name: 'Objets' });
    await user.click(await within(items).findByRole('button', { name: 'Retirer Scie' }));
    await waitFor(() =>
      expect(api.find(`PATCH ${B}/sheets/s1`)[1]?.body).toEqual({ item_ids: ['i1'] }),
    );
    await user.click(await within(items).findByRole('button', { name: 'Retirer Perceuse' }));
    await waitFor(() =>
      expect(api.find(`PATCH ${B}/sheets/s1`)[2]?.body).toEqual({ item_ids: [] }),
    );

    const due = screen.getByRole('region', { name: 'Retour prévu' });
    fireEvent.change(within(due).getByLabelText(/^Date de retour prévue/), {
      target: { value: '2099-02-01T10:00' },
    });
    await user.type(within(due).getByRole('textbox', { name: 'Motif (facultatif)' }), 'Expo');
    await user.click(within(due).getByRole('button', { name: 'Enregistrer' }));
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

describe('SheetSlideout approval', () => {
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
