import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { saveDownload } from '../../lib/download';
import { Permissions } from '../../lib/permissions';
import { type ApiCall, mockApi, page, problem, renderApp } from '../../test/app';
import { chooseOption } from '../../test/fields';
import { item, stubObjectUrls } from '../../test/stockFixtures';
import { LabelTab } from './LabelTab';

vi.mock('../../lib/download', () => ({ saveDownload: vi.fn() }));
afterEach(() => {
  vi.unstubAllGlobals();
  vi.clearAllMocks();
});

const B = '/v1/inventory';
const templates = [
  { id: 'mini', width_mm: 20, height_mm: 20, logo: false },
  { id: 'small', width_mm: 40, height_mm: 20, logo: true },
  { id: 'medium', width_mm: 62, height_mm: 29, logo: true },
  { id: 'large', width_mm: 90, height_mm: 50, logo: true },
];
const svg = (template: string) =>
  new Response(`<svg data-template="${template}"/>`, {
    headers: {
      'Content-Type': 'image/svg+xml',
      'Content-Disposition': `inline; filename="A-7K3QZ0MD-${template}.svg"`,
    },
  });

describe('label templates', () => {
  it('uses the selected template for preview, download and queued printing', async () => {
    stubObjectUrls();
    const api = mockApi({
      [`GET ${B}/label-templates`]: page(templates),
      [`GET ${B}/items/i1/label.svg`]: ({ query }: ApiCall) =>
        svg(query.get('template') ?? 'medium'),
      [`POST ${B}/items/i1/print-label`]: { copies: 3, template: 'large' },
    });
    renderApp(<LabelTab item={item()} />, { permissions: [Permissions.labelPrint] });
    const user = userEvent.setup();
    await screen.findByRole('img');
    await chooseOption(user, "Format de l'étiquette", /Grand outil/);
    await waitFor(() =>
      expect(api.find(`GET ${B}/items/i1/label.svg`).at(-1)?.query.get('template')).toBe('large'),
    );
    const download = screen.getByRole('button', { name: 'Télécharger le SVG' });
    await waitFor(() => expect(download).toBeEnabled());
    await user.click(download);
    expect(saveDownload).toHaveBeenCalledWith(
      expect.objectContaining({ filename: 'A-7K3QZ0MD-large.svg' }),
    );
    const copies = screen.getByRole('spinbutton');
    await user.clear(copies);
    await user.type(copies, '3');
    await user.click(screen.getByRole('button', { name: "Imprimer l'étiquette" }));
    await waitFor(() =>
      expect(api.find(`POST ${B}/items/i1/print-label`)[0]?.body).toEqual({
        copies: 3,
        template: 'large',
      }),
    );
  });

  it('blocks printing when the selected QR cannot fit and keeps print permissions', async () => {
    stubObjectUrls();
    mockApi({
      [`GET ${B}/label-templates`]: page(templates),
      [`GET ${B}/items/i1/label.svg`]: ({ query }: ApiCall) =>
        query.get('template') === 'mini' ? problem(422, 'label_too_small') : svg('medium'),
    });
    const { unmount } = renderApp(<LabelTab item={item()} />, {
      permissions: [Permissions.labelPrint],
    });
    await screen.findByRole('img');
    await chooseOption(userEvent.setup(), "Format de l'étiquette", /Mini/);
    expect(await screen.findByRole('alert')).toHaveTextContent(
      /Choisissez une étiquette plus grande/,
    );
    expect(screen.getByRole('button', { name: "Imprimer l'étiquette" })).toBeDisabled();
    expect(screen.getByRole('button', { name: 'Télécharger le SVG' })).toBeDisabled();
    unmount();
    renderApp(<LabelTab item={item()} />);
    expect(screen.queryByRole('button', { name: "Imprimer l'étiquette" })).not.toBeInTheDocument();
  });
});
