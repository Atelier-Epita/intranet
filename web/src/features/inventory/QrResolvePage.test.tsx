import { screen, waitFor } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { setBorrowingContext } from '../../lib/borrowingContext';
import { Permissions } from '../../lib/permissions';
import { mockApi, problem } from '../../test/app';
import { renderWithRouter } from '../../test/router';
import { item } from '../../test/stockFixtures';
import { QrResolvePage } from './QrResolvePage';

const perms = [Permissions.inventoryRead];

describe('QrResolvePage', () => {
  it('opens the item details of the inventory', async () => {
    mockApi({ 'GET /v1/inventory/resolve/A-7K3QZ0MD': item() });
    const { router } = renderWithRouter(<QrResolvePage code="A-7K3QZ0MD" />, {
      url: '/app/q/A-7K3QZ0MD',
      permissions: perms,
    });
    await waitFor(() => expect(router.state.location.pathname).toBe('/app/inventory'));
    expect(router.state.location.search).toMatchObject({ panel: 'item', id: 'i1' });
  });

  it('returns to the ongoing borrowing action of the tab with the item', async () => {
    setBorrowingContext('/app/borrowing?panel=sheet&id=s1');
    mockApi({ 'GET /v1/inventory/resolve/A-7K3QZ0MD': item() });
    const { router } = renderWithRouter(<QrResolvePage code="A-7K3QZ0MD" />, {
      url: '/app/q/A-7K3QZ0MD',
      permissions: perms,
    });
    await waitFor(() => expect(router.state.location.pathname).toBe('/app/borrowing'));
    expect(router.state.location.search).toMatchObject({ panel: 'sheet', id: 's1', add: 'i1' });
  });

  it('opens the production item of a P- code', async () => {
    mockApi({ 'GET /v1/projects/items/by-code/P-7K3QZ0MD': { id: 'I1', project_id: 'PR1' } });
    const { router } = renderWithRouter(<QrResolvePage code="P-7K3QZ0MD" />, {
      url: '/app/q/P-7K3QZ0MD',
      permissions: perms,
    });
    await waitFor(() => expect(router.state.location.pathname).toBe('/app/projects'));
    expect(router.state.location.search).toMatchObject({
      panel: 'project',
      id: 'PR1',
      tab: 'production',
      modal: 'production-item',
      item: 'I1',
    });
  });

  it('opens the location of an L- code', async () => {
    mockApi({ 'GET /v1/inventory/locations/by-code/L-7K3QZ0MD': { id: 'l1' } });
    const { router } = renderWithRouter(<QrResolvePage code="L-7K3QZ0MD" />, {
      url: '/app/q/L-7K3QZ0MD',
      permissions: perms,
    });
    await waitFor(() => expect(router.state.location.pathname).toBe('/app/inventory'));
    expect(router.state.location.search).toMatchObject({ panel: 'location', id: 'l1' });
  });

  it('reports unknown codes', async () => {
    mockApi({ 'GET /v1/inventory/resolve/ZZ-0000': problem(404, 'item_not_found') });
    renderWithRouter(<QrResolvePage code="ZZ-0000" />, {
      url: '/app/q/ZZ-0000',
      permissions: perms,
    });
    expect(await screen.findByRole('heading', { name: 'Étiquette ZZ-0000' })).toBeInTheDocument();
    expect(await screen.findByRole('alert')).toBeInTheDocument();
  });
});
