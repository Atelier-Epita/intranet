import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { mockApi } from '../../test/app';
import { renderWithRouter } from '../../test/router';
import { ResourceLink } from './HoverCard';
import { HOVER_REGISTRY } from './registry';
import type { HoverKind } from './types';
import { HOVER_KINDS } from './types';

describe('hovercard', () => {
  it('registers a definition for every kind', () => {
    for (const kind of HOVER_KINDS) {
      expect(HOVER_REGISTRY[kind].target('X1').search).toBeTruthy();
    }
  });

  it('fetches nothing until the link is focused or hovered, then shows a short summary', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      'GET /v1/finance/customers/C1': {
        id: 'C1',
        name: 'Acme',
        account_code: '411ACME',
        phone: '0102030405',
      },
    });
    renderWithRouter(
      <ResourceLink kind="customer" id="C1">
        Acme link
      </ResourceLink>,
    );
    await screen.findByRole('link', { name: 'Acme link' });
    expect(api.calls).toHaveLength(0);
    await user.tab();
    expect(await screen.findByText('411ACME', {}, { timeout: 3000 })).toBeInTheDocument();
    expect(screen.getByText('0102030405')).toBeInTheDocument();
    expect(api.find('GET /v1/finance/customers/C1')).toHaveLength(1);
  });

  it('summarizes every kind from its resource', async () => {
    const api = mockApi({
      'GET /v1/members/X1': {
        display_name: 'Ada',
        workspace_email: 'a@x.fr',
        poles: ['tech'],
        status: 'active',
      },
      'GET /v1/projects/X1': { name: 'Proj', status: 'draft', member_ids: ['a'], tags: ['t'] },
      'GET /v1/inventory/items/X1': {
        name: 'Drill',
        short_code: 'D1',
        status: 'available',
        kind: 'tool',
        quantity: 2,
        unit: 'piece',
        brand: 'B',
      },
      'GET /v1/inventory/locations/X1': { name: 'Shelf', path: 'A / Shelf' },
      'GET /v1/events/X1': { title: 'Open', starts_at: '2026-01-01T10:00:00Z', location: 'Lab' },
      'GET /v1/borrowing/sheets/X1': {
        borrower: { display_name: 'Bob' },
        status: 'draft',
        lines: [{}],
        due_at: '2026-01-02T10:00:00Z',
        purpose: 'x',
      },
      'GET /v1/finance/customers/X1': { name: 'C', emails: ['c@x.fr'], address: { city: 'Paris' } },
      'GET /v1/finance/suppliers/X1': { name: 'S' },
      'GET /v1/finance/quotes/X1': {
        number: 'D-1',
        subject: 'Sub',
        status: 'draft',
        totals: { gross_cents: 100 },
        valid_until: '2026-02-01',
      },
      'GET /v1/finance/invoices/X1': { subject: 'Inv', status: 'draft', due_date: '2026-02-01' },
      'GET /v1/finance/purchases/X1': { title: 'Buy', status: 'draft', totals: { gross_cents: 5 } },
      'GET /v1/finance/expenses/X1': {
        title: 'Taxi',
        status: 'draft',
        amount_cents: 900,
        date: '2026-01-03',
      },
      'GET /v1/sales/orders/X1': {
        number: 'O-1',
        subject: 'S',
        status: 'draft',
        totals: { gross_cents: 1 },
        delivery_date: '2026-03-01',
      },
      'GET /v1/sales/products/X1': { name: 'Mug', sku: 'M', price_cents: 500, kind: 'good' },
      'GET /v1/devices/X1': { name: 'Printer', model: 'K', status: 'online' },
    });
    const ctx = { t: (k: string) => k, lang: 'fr' };
    for (const kind of HOVER_KINDS as readonly HoverKind[]) {
      const summary = await HOVER_REGISTRY[kind].load('X1', new AbortController().signal, ctx);
      expect(summary.title, kind).toBeTruthy();
    }
    expect(api.calls.length).toBe(HOVER_KINDS.length);
  });
});
