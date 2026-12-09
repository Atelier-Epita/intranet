import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { mockApi } from '../../test/app';
import { renderWithRouter } from '../../test/router';
import { order, orderLine } from '../../test/salesFixtures';
import { OrderStock } from './OrderStock';

vi.setConfig({ testTimeout: 60_000 });
afterEach(() => vi.unstubAllGlobals());

const B = '/v1/sales/orders/O1/stock';
const reservation = {
  id: 'R1',
  order_id: 'O1',
  line_id: 'L1',
  item_id: 'I1',
  quantity: 10,
  held: 6,
  missing: 4,
  status: 'short',
  need_id: 'N1',
  created_at: '2026-12-09T10:00:00Z',
  updated_at: '2026-12-09T10:00:00Z',
};
const view = { items: [reservation], summary: { lines: 1, held: 6, missing: 4, failed: 0 } };
const o = order({
  status: 'confirmed',
  lines: [orderLine({ id: 'L1', description: 'Sweat blanc' })],
  capabilities: { receive: true },
});

describe('OrderStock', () => {
  it('shows what is reserved and missing, and syncs on demand', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      [`GET ${B}`]: view,
      [`POST ${B}/sync`]: {
        items: [{ ...reservation, held: 10, missing: 0, status: 'reserved' }],
        summary: { lines: 1, held: 10, missing: 0, failed: 0 },
      },
    });
    renderWithRouter(<OrderStock order={o} />, {});
    const row = (await screen.findByText('Sweat blanc')).closest('li');
    expect(row).not.toBeNull();
    const li = within(row as HTMLElement);
    expect(li.getByText('Partiel')).toBeInTheDocument();
    expect(li.getByText(/Manquant : 4/)).toBeInTheDocument();
    expect(li.getByText("Besoin d'achat ouvert")).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Actualiser le stock' }));
    expect(await screen.findByText('Réservé')).toBeInTheDocument();
    expect(api.find(`POST ${B}/sync`)).toHaveLength(1);
  });

  it('shows a failed line with its cause and hides the section for a draft', async () => {
    mockApi({
      [`GET ${B}`]: {
        ...view,
        items: [{ ...reservation, status: 'failed', error: 'not_consumable' }],
      },
    });
    const { unmount } = renderWithRouter(<OrderStock order={{ ...o, capabilities: {} }} />, {});
    expect(await screen.findByText('À réessayer')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Actualiser le stock' })).toBeNull();
    unmount();
    const api = mockApi({});
    renderWithRouter(<OrderStock order={{ ...o, status: 'draft' }} />, {});
    await waitFor(() => expect(screen.queryByText('Stock réservé')).toBeNull());
    expect(api.find(`GET ${B}`)).toHaveLength(0);
  });

  it('shows nothing when no line reserves stock', async () => {
    mockApi({ [`GET ${B}`]: { items: [], summary: { lines: 0, held: 0, missing: 0, failed: 0 } } });
    renderWithRouter(<OrderStock order={o} />, {});
    await waitFor(() => expect(screen.queryByText('Stock réservé')).toBeNull());
  });
});
