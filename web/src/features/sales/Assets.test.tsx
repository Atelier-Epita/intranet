import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page, problem } from '../../test/app';
import { renderWithRouter } from '../../test/router';
import { asset, category, product, SELLER, variant } from '../../test/salesFixtures';
import { chooseOption } from '../../test/ui';
import { ProductAssets } from './ProductAssets';

const B = '/v1/sales/products/P1/assets';

describe('ProductAssets', () => {
  it('uploads a design file and attaches it to the product', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      [`GET ${B}`]: page([]),
      'POST /v1/files': { id: 'F9', name: 'motif.pes' },
      [`POST ${B}`]: asset({ id: 'A9', name: 'motif.pes' }),
    });
    renderWithRouter(<ProductAssets product={product()} />, { permissions: SELLER });
    expect(await screen.findByText('Aucun fichier joint.')).toBeInTheDocument();
    await chooseOption(user, 'Portée', 'Chaque unité');
    const input = document.querySelector('input[type="file"]') as HTMLInputElement;
    await user.upload(input, new File(['#PES0001'], 'motif.pes'));
    await waitFor(() => expect(api.find(`POST ${B}`)).toHaveLength(1));
    const form = api.find('POST /v1/files')[0]?.body as FormData;
    expect(form.get('owner')).toBe('atl:sales:*:product/P1');
    expect(form.get('purpose')).toBe('design');
    expect(api.find(`POST ${B}`)[0]?.body).toEqual({
      file_id: 'F9',
      name: 'motif.pes',
      role: 'design',
      scope: 'unit',
      notes: '',
      values: {},
    });
  });

  it('shows upload errors and hides upload without the rights', async () => {
    const user = userEvent.setup();
    mockApi({ [`GET ${B}`]: page([]), 'POST /v1/files': problem(415, 'unsupported_media_type') });
    const { unmount } = renderWithRouter(<ProductAssets product={product()} />, {
      permissions: SELLER,
    });
    const input = (await screen.findByText('Aucun fichier joint.')).ownerDocument.querySelector(
      'input[type="file"]',
    ) as HTMLInputElement;
    await user.upload(input, new File(['x'], 'a.stl'));
    expect(await screen.findByRole('alert')).toBeInTheDocument();
    unmount();
    mockApi({ [`GET ${B}`]: page([asset()]) });
    renderWithRouter(<ProductAssets product={product()} />, {
      permissions: [Permissions.salesAssetRead, Permissions.salesAssetCreate],
    });
    await screen.findByRole('rowheader', { name: 'logo.dst' });
    expect(document.querySelector('input[type="file"]')).toBeNull();
  });

  it('opens, edits and deletes an asset', async () => {
    const user = userEvent.setup();
    const open = vi.fn();
    vi.stubGlobal('open', open);
    const api = mockApi({
      [`GET ${B}`]: page([asset()]),
      'GET /v1/files/F1/url': { url: 'https://s3/f1', variant: 'original', expires_at: 'x' },
      [`PATCH ${B}/A1`]: asset({ name: 'Logo final' }),
      [`DELETE ${B}/A1`]: noContent(),
    });
    renderWithRouter(<ProductAssets product={product()} />, { permissions: SELLER });
    const row = (await screen.findByRole('rowheader', { name: 'logo.dst' })).closest(
      'tr',
    ) as HTMLElement;
    await user.click(within(row).getByRole('button', { name: /Actions/ }));
    await user.click(await screen.findByRole('menuitem', { name: 'Ouvrir' }));
    await waitFor(() => expect(open).toHaveBeenCalledWith('https://s3/f1', '_blank', 'noopener'));

    await user.click(within(row).getByRole('button', { name: /Actions/ }));
    await user.click(await screen.findByRole('menuitem', { name: 'Modifier' }));
    const dialog = await screen.findByRole('dialog', { name: 'logo.dst' });
    const name = within(dialog).getByRole('textbox', { name: /Nom/ });
    await user.clear(name);
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    expect(within(dialog).getByText('Ce champ est obligatoire.')).toBeInTheDocument();
    await user.type(name, 'Logo final');
    await user.type(within(dialog).getByRole('textbox', { name: 'Notes' }), 'Fil doré');
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find(`PATCH ${B}/A1`)).toHaveLength(1));
    expect(api.find(`PATCH ${B}/A1`)[0]?.body).toEqual({
      name: 'Logo final',
      role: 'design',
      scope: 'order',
      notes: 'Fil doré',
      values: {},
    });

    await user.click(within(row).getByRole('button', { name: /Actions/ }));
    await user.click(await screen.findByRole('menuitem', { name: 'Supprimer' }));
    const confirm = await screen.findByRole('dialog', { name: /Retirer « logo/ });
    await user.click(within(confirm).getByRole('button', { name: 'Supprimer' }));
    await waitFor(() => expect(api.find(`DELETE ${B}/A1`)).toHaveLength(1));
  });

  it('attaches a picture to one variant', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      [`GET ${B}`]: page([asset({ values: { size: 'M' }, name: 'dos.png' })]),
      'POST /v1/files': { id: 'F9', name: 'bleu.png' },
      [`POST ${B}`]: asset(),
    });
    const sizes = product({
      variants: [variant(), variant({ sku: 'TS-01-M', values: { size: 'M' } })],
    });
    renderWithRouter(<ProductAssets product={sizes} schema={category().attributes} />, {
      permissions: SELLER,
    });
    const row = (await screen.findByRole('rowheader', { name: 'dos.png' })).closest(
      'tr',
    ) as HTMLElement;
    expect(within(row).getByText('M')).toBeInTheDocument();
    await chooseOption(user, 'Taille', 'S');
    const input = document.querySelector('input[type="file"]') as HTMLInputElement;
    await user.upload(input, new File(['x'], 'bleu.png', { type: 'image/png' }));
    await waitFor(() => expect(api.find(`POST ${B}`)).toHaveLength(1));
    expect(api.find(`POST ${B}`)[0]?.body).toMatchObject({ values: { size: 'S' } });
  });
});
