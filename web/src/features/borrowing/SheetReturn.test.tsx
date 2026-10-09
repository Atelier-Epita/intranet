import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { getBorrowingContext } from '../../lib/borrowingContext';
import { Permissions } from '../../lib/permissions';
import { problem } from '../../test/app';
import { imageFile, removeCamera } from '../../test/camera';
import { renderWithRouter } from '../../test/router';
import { detection, sheetApi } from '../../test/sheetApi';
import { sheet } from '../../test/stockFixtures';
import { SheetSlideout } from './SheetSlideout';

beforeEach(() => {
  removeCamera();
});

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
  sessionStorage.clear();
});

const B = '/v1/borrowing';
const checkedOut = sheet({
  status: 'partially_returned',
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

function open(extra = '') {
  return renderWithRouter(<SheetSlideout />, {
    url: `/app/borrowing?panel=sheet&id=s1${extra}`,
    permissions: [Permissions.borrowingRead],
  });
}

describe('SheetSlideout return', () => {
  it('records a partial return with photos, detection and a note', async () => {
    const user = userEvent.setup();
    const api = sheetApi(checkedOut, {
      [`POST ${B}/sheets/s1/returns`]: {
        ...checkedOut,
        status: 'returned',
        returned_at: '2026-10-09T10:00:00Z',
      },
      [`POST ${B}/sheets/s1/detect-items`]: {
        ...detection,
        suggestions: [
          { ...detection.suggestions[1], item_id: 'i3', name: 'Ponceuse', on_sheet: true },
        ],
      },
    });
    open('&add=i1');
    const form = await screen.findByRole('region', { name: 'Retour des objets' });
    expect(screen.getAllByText('En retard').length).toBeGreaterThan(0);
    expect(screen.getByText('RAS')).toBeInTheDocument();
    expect(screen.getByText('Rappel de retard envoyé')).toBeInTheDocument();
    await waitFor(() =>
      expect(within(form).getByRole('checkbox', { name: /Perceuse/ })).toBeChecked(),
    );
    expect(within(form).queryByRole('checkbox', { name: /Rabot/ })).not.toBeInTheDocument();
    await user.upload(within(form).getByLabelText('Ajouter une photo'), imageFile());
    await user.click(await within(form).findByRole('button', { name: 'Cocher' }));
    expect(within(form).getByRole('checkbox', { name: /Ponceuse/ })).toBeChecked();
    await user.type(within(form).getByRole('textbox', { name: /État des objets/ }), 'Rayure');
    await user.click(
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
    const user = userEvent.setup();
    const api = sheetApi(checkedOut, {
      [`POST ${B}/sheets/s1/returns`]: problem(409, 'sheet_not_active'),
    });
    open();
    const form = await screen.findByRole('region', { name: 'Retour des objets' });
    expect(getBorrowingContext()).toBe('/app/borrowing?panel=sheet&id=s1');
    expect(within(form).getByRole('button', { name: /Enregistrer le retour/ })).toBeDisabled();
    await user.click(within(form).getByRole('button', { name: 'Tout cocher' }));
    await user.click(within(form).getByRole('checkbox', { name: /Perceuse/ }));
    await user.upload(within(form).getByLabelText('Photographier une étiquette'), imageFile());
    await waitFor(() => expect(api.find(`POST ${B}/sheets/s1/detect-items`)).toHaveLength(1));
    await user.click(
      within(form).getByRole('button', { name: 'Enregistrer le retour de 1 objet' }),
    );
    expect(await screen.findByText("Cette fiche n'est pas en cours.")).toBeInTheDocument();
  });
});
