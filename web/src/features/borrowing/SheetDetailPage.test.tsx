import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Sheet } from '../../api/borrowingTypes';
import { getBorrowingContext } from '../../lib/borrowingContext';
import { Permissions } from '../../lib/permissions';
import { mockApi, problem, renderApp } from '../../test/app';
import { imageFile, removeCamera } from '../../test/camera';
import { item, sheet } from '../../test/stockFixtures';
import { SheetDetailPage } from './SheetDetailPage';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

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
const files = {
  'GET /v1/files/f1/url': { url: 'https://s3/f1', variant: 'thumb', expires_at: '' },
  'GET /v1/files/sig/url': { url: 'https://s3/sig', variant: 'thumb', expires_at: '' },
  'GET /v1/files/r1/url': { url: 'https://s3/r1', variant: 'thumb', expires_at: '' },
};
const detection = {
  codes: [{ image_index: 0, text: 'x', format: 'qr' }],
  suggestions: [
    {
      code: 'B',
      image_index: 0,
      item_id: 'i2',
      name: 'Scie',
      status: 'disponible',
      available: true,
      on_sheet: false,
      returned: false,
    },
    {
      code: 'A',
      image_index: 0,
      item_id: 'i1',
      name: 'Perceuse',
      status: 'disponible',
      available: true,
      on_sheet: true,
      returned: false,
    },
  ],
  unresolved: ['ZZ-0000'],
};

/** Stateful sheet store: PATCH applies the patch, actions set the status. */
function sheetApi(initial: Sheet, extra: Record<string, unknown> = {}) {
  let current = initial;
  const set = (next: Partial<Sheet>) => {
    current = { ...current, ...next, version: current.version + 1 };
    return current;
  };
  return mockApi({
    ...files,
    [`GET ${B}/sheets/s1`]: () => current,
    [`PATCH ${B}/sheets/s1`]: (c: {
      body: { item_ids?: string[]; checkout_photo_ids?: string[] };
    }) =>
      set({
        ...(c.body.checkout_photo_ids ? { checkout_photo_ids: c.body.checkout_photo_ids } : {}),
        ...(c.body.item_ids
          ? {
              lines: c.body.item_ids.map((id) => ({
                item_id: id,
                name: id === 'i1' ? 'Perceuse' : 'Scie',
              })),
            }
          : {}),
      }),
    'POST /v1/files': (c: { body: FormData }) => ({
      id: c.body.get('purpose') === 'signature' ? 'sig' : 'f1',
    }),
    [`POST ${B}/sheets/s1/detect-items`]: detection,
    [`POST ${B}/sheets/s1/submit`]: () =>
      set({
        status: 'en_attente_validation',
        submitted_at: '2026-10-07T09:00:00Z',
        signature: { file_id: 'sig', signer_name: 'Ada', signed_at: '' },
      }),
    [`POST ${B}/sheets/s1/approve`]: () =>
      set({ status: 'en_cours', approved_at: '2026-10-07T09:30:00Z' }),
    [`POST ${B}/sheets/s1/cancel`]: () =>
      set({ status: 'annule', cancelled_at: '2026-10-07T10:00:00Z' }),
    ...extra,
  });
}

describe('SheetDetailPage draft', () => {
  it('adds checkout photos, accepts detected items, signs and submits', async () => {
    const api = sheetApi(sheet());
    renderApp(<SheetDetailPage sheetId="s1" />, { permissions: [Permissions.borrowingRead] });
    expect(
      await screen.findByRole('heading', { name: 'Emprunt de Ada Lovelace' }),
    ).toBeInTheDocument();
    expect(getBorrowingContext()).toBe('/app/borrowing/s1');

    const photos = screen
      .getByRole('heading', { name: 'Photos de sortie' })
      .closest('section') as HTMLElement;
    await userEvent.upload(within(photos).getByLabelText('Ajouter une photo'), imageFile());
    expect(await within(photos).findByText('Codes inconnus : ZZ-0000')).toBeInTheDocument();
    const upload = api.find('POST /v1/files')[0]?.body as FormData;
    expect(upload.get('owner')).toBe('atl:borrowing:paris:sheet/s1');
    expect(upload.get('purpose')).toBe('checkout');
    await waitFor(() =>
      expect(api.find(`PATCH ${B}/sheets/s1`)[0]?.body).toEqual({ checkout_photo_ids: ['f1'] }),
    );
    expect(within(photos).getByText('Sur la fiche')).toBeInTheDocument();
    await userEvent.click(within(photos).getByRole('button', { name: 'Ajouter' }));
    await waitFor(() =>
      expect(api.find(`PATCH ${B}/sheets/s1`)[1]?.body).toEqual({ item_ids: ['i1', 'i2'] }),
    );
    expect(await screen.findByRole('heading', { name: '2 objets' })).toBeInTheDocument();
    await userEvent.click(
      await within(photos).findByRole('button', { name: 'Retirer Photo de sortie n° 1' }),
    );
    await waitFor(() =>
      expect(api.find(`PATCH ${B}/sheets/s1`)[2]?.body).toEqual({ checkout_photo_ids: [] }),
    );

    const signButton = screen.getByRole('button', { name: 'Signer et envoyer en validation' });
    expect(signButton).toBeDisabled();
    await userEvent.click(screen.getByRole('checkbox', { name: /nom tapé/ }));
    await userEvent.clear(screen.getByLabelText('Nom du signataire'));
    await userEvent.type(screen.getByLabelText('Nom du signataire'), 'Ada');
    await userEvent.click(signButton);
    expect(await screen.findByRole('heading', { name: 'Validation' })).toBeInTheDocument();
    expect(api.find(`POST ${B}/sheets/s1/submit`)[0]?.body).toEqual({
      signature_file_id: 'sig',
      signer_name: 'Ada',
    });
    expect(getBorrowingContext()).toBeUndefined();
    expect(screen.getByText('Signée par Ada et envoyée en validation')).toBeInTheDocument();
    expect(await screen.findByRole('img', { name: 'Signature de Ada' })).toBeInTheDocument();
    expect(screen.getByText(/En attente d'un membre habilité/)).toBeInTheDocument();
  });

  it('shows the missing items error returned on submit next to the items', async () => {
    const api = sheetApi(sheet({ lines: [] }), {
      'POST /v1/files': { id: 'sig' },
      [`POST ${B}/sheets/s1/submit`]: problem(422, 'validation_failed', {
        fields: { item_ids: 'required' },
      }),
    });
    renderApp(<SheetDetailPage sheetId="s1" />, { permissions: [Permissions.borrowingRead] });
    const items = (await screen.findByRole('heading', { name: 'Objets' })).closest(
      'section',
    ) as HTMLElement;
    expect(within(items).getByText(/au moins un objet/)).not.toHaveAttribute('role');
    await userEvent.click(screen.getByRole('checkbox', { name: /nom tapé/ }));
    await userEvent.type(screen.getByLabelText('Nom du signataire'), 'Ada');
    await userEvent.click(screen.getByRole('button', { name: 'Signer et envoyer en validation' }));
    await waitFor(() => expect(api.find(`POST ${B}/sheets/s1/submit`)).toHaveLength(1));
    expect(await within(items).findByRole('alert')).toHaveTextContent(/au moins un objet/);
    expect(screen.getAllByRole('alert')).toHaveLength(2);
  });

  it('edits items and due date, adds scanned items and cancels', async () => {
    const api = sheetApi(sheet(), {
      'GET /v1/inventory/items/i2': item({ id: 'i2', name: 'Scie' }),
    });
    const onAdded = vi.fn();
    renderApp(<SheetDetailPage sheetId="s1" added="i2" onAdded={onAdded} />, {
      permissions: [Permissions.borrowingRead],
    });
    await waitFor(() =>
      expect(api.find(`PATCH ${B}/sheets/s1`)[0]?.body).toEqual({ item_ids: ['i1', 'i2'] }),
    );
    expect(onAdded).toHaveBeenCalled();
    const items = screen.getByRole('heading', { name: 'Objets' }).closest('section') as HTMLElement;
    await userEvent.click(await within(items).findByRole('button', { name: 'Retirer Scie' }));
    await waitFor(() =>
      expect(api.find(`PATCH ${B}/sheets/s1`)[1]?.body).toEqual({ item_ids: ['i1'] }),
    );
    await userEvent.click(await within(items).findByRole('button', { name: 'Retirer Perceuse' }));
    await waitFor(() =>
      expect(api.find(`PATCH ${B}/sheets/s1`)[2]?.body).toEqual({ item_ids: [] }),
    );
    expect(await screen.findByText(/au moins un objet/)).toBeInTheDocument();

    const due = screen.getByRole('form', { name: 'Retour prévu' });
    fireEvent.change(within(due).getByLabelText('Date de retour prévue'), {
      target: { value: '2099-02-01T10:00' },
    });
    await userEvent.type(within(due).getByLabelText('Motif (facultatif)'), 'Expo');
    await userEvent.click(within(due).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() =>
      expect(api.find(`PATCH ${B}/sheets/s1`)[3]?.body).toEqual({
        due_at: new Date('2099-02-01T10:00').toISOString(),
        purpose: 'Expo',
      }),
    );
    await userEvent.click(screen.getByRole('button', { name: 'Annuler la fiche' }));
    await userEvent.click(screen.getByRole('button', { name: /Confirmer/ }));
    expect(await screen.findByText('Annulé')).toBeInTheDocument();
    expect(screen.getByText('Fiche annulée')).toBeInTheDocument();
  });
});

describe('SheetDetailPage approval', () => {
  it('lets a member approve their own sheet', async () => {
    sheetApi(sheet({ status: 'en_attente_validation', checkout_photo_ids: ['f1'] }));
    renderApp(<SheetDetailPage sheetId="s1" />, {
      permissions: [Permissions.borrowingRead, Permissions.borrowingApprove],
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Valider ma propre fiche' }));
    expect(await screen.findByText('Sortie validée')).toBeInTheDocument();
    expect(await screen.findByRole('img', { name: 'Photo de sortie n° 1' })).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: 'Retour des objets' })).toBeInTheDocument();
  });

  it('shows approval errors', async () => {
    sheetApi(
      sheet({
        status: 'en_attente_validation',
        borrower: { kind: 'external', person_id: 'p1', display_name: 'Jean' },
      }),
      {
        [`POST ${B}/sheets/s1/approve`]: problem(409, 'items_unavailable'),
      },
    );
    renderApp(<SheetDetailPage sheetId="s1" />, {
      permissions: [Permissions.borrowingRead, Permissions.borrowingApprove],
    });
    expect(await screen.findByRole('link', { name: 'Jean' })).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Valider la sortie' }));
    expect(await screen.findByText(/ne sont pas disponibles/)).toBeInTheDocument();
  });
});

describe('SheetDetailPage return', () => {
  const checkedOut = sheet({
    status: 'partiellement_rendu',
    overdue: true,
    lines: [
      { item_id: 'i1', name: 'Perceuse', short_code: 'A-7K3QZ0MD' },
      { item_id: 'i3', name: 'Ponceuse' },
      { item_id: 'i4', name: 'Rabot', returned_at: '2026-10-08T10:00:00Z', return_id: 'r0' },
    ],
    returns: [
      {
        id: 'r0',
        item_ids: ['i4'],
        photo_ids: ['r1'],
        condition_note: 'RAS',
        returned_by: 'kc-1',
        at: '2026-10-08T10:00:00Z',
      },
    ],
    reminders: { overdue_at: '2026-10-15T08:00:00Z' },
    approved_at: '2026-10-07T09:30:00Z',
  });

  it('records a partial return with photos, detection and a note', async () => {
    const api = sheetApi(checkedOut, {
      [`POST ${B}/sheets/s1/returns`]: {
        ...checkedOut,
        status: 'rendu',
        returned_at: '2026-10-09T10:00:00Z',
      },
      [`POST ${B}/sheets/s1/detect-items`]: {
        ...detection,
        suggestions: [
          { ...detection.suggestions[1], item_id: 'i3', name: 'Ponceuse', on_sheet: true },
        ],
      },
    });
    renderApp(<SheetDetailPage sheetId="s1" added="i1" onAdded={vi.fn()} />, {
      permissions: [Permissions.borrowingRead],
    });
    expect(await screen.findByText('En retard')).toBeInTheDocument();
    expect(screen.getByText('RAS')).toBeInTheDocument();
    expect(screen.getByText('Rappel de retard envoyé')).toBeInTheDocument();
    const form = screen.getByRole('form', { name: 'Retour des objets' });
    expect(within(form).getByRole('checkbox', { name: /Perceuse/ })).toBeChecked();
    expect(within(form).queryByRole('checkbox', { name: /Rabot/ })).not.toBeInTheDocument();
    await userEvent.upload(within(form).getByLabelText('Ajouter une photo'), imageFile());
    await userEvent.click(await within(form).findByRole('button', { name: 'Cocher' }));
    expect(within(form).getByRole('checkbox', { name: /Ponceuse/ })).toBeChecked();
    await userEvent.type(within(form).getByLabelText(/État des objets/), 'Rayure');
    await userEvent.click(
      within(form).getByRole('button', { name: 'Enregistrer le retour de 2 objets' }),
    );
    await waitFor(() =>
      expect(api.find(`POST ${B}/sheets/s1/returns`)[0]?.body).toEqual({
        item_ids: ['i1', 'i3'],
        photo_ids: ['f1'],
        condition_note: 'Rayure',
      }),
    );
    expect(await screen.findByText('Tous les objets sont rendus')).toBeInTheDocument();
    expect(getBorrowingContext()).toBeUndefined();
  });

  it('ticks items from a manual selection and the photo fallback scanner', async () => {
    const api = sheetApi(checkedOut, {
      [`POST ${B}/sheets/s1/returns`]: problem(409, 'sheet_not_active'),
    });
    renderApp(<SheetDetailPage sheetId="s1" />, { permissions: [Permissions.borrowingRead] });
    const form = await screen.findByRole('form', { name: 'Retour des objets' });
    expect(within(form).getByRole('button', { name: /Enregistrer le retour/ })).toBeDisabled();
    await userEvent.click(within(form).getByRole('button', { name: 'Tout cocher' }));
    await userEvent.click(within(form).getByRole('checkbox', { name: /Perceuse/ }));
    await userEvent.upload(within(form).getByLabelText('Photographier une étiquette'), imageFile());
    await waitFor(() => expect(api.find(`POST ${B}/sheets/s1/detect-items`)).toHaveLength(1));
    await userEvent.click(
      within(form).getByRole('button', { name: 'Enregistrer le retour de 1 objet' }),
    );
    expect(await screen.findByText("Cette fiche n'est pas en cours.")).toBeInTheDocument();
    expect(api.find(`GET ${B}/sheets/s1`).length).toBeGreaterThan(0);
  });
});
