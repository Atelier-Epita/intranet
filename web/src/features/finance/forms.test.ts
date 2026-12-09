import { describe, expect, it } from 'vitest';
import { visibleNavItems } from '../../app/nav';
import { createCan, Permissions } from '../../lib/permissions';
import { invoice } from '../../test/financeFixtures';
import { project } from '../../test/projectFixtures';
import { projectTabs } from '../projects/ProjectPanel';
import { canSeeTreasury, paymentAccess, visibleFinanceSections } from './access';
import { docInput, docValues } from './docForm';
import { emptyRow, previewTotals, rowNet, rowsFromLines, rowsToLines } from './lineRows';
import { partyInput, partyValues, splitEmails } from './partyForm';
import { amountDue, isOverdue, statusTone } from './queries';

describe('access', () => {
  it('accepts the new payment permissions or the invoice fallback', () => {
    expect(paymentAccess(createCan([Permissions.paymentRead]))).toEqual({
      read: true,
      record: false,
      confirm: false,
    });
    expect(paymentAccess(createCan([Permissions.invoiceRead, Permissions.invoiceIssue]))).toEqual({
      read: true,
      record: true,
      confirm: true,
    });
    expect(paymentAccess(createCan([Permissions.paymentConfirm])).confirm).toBe(true);
    expect(paymentAccess(createCan([])).read).toBe(false);
  });

  it('filters sections and the project treasury', () => {
    const keys = visibleFinanceSections(createCan([Permissions.expenseSubmit])).map((s) => s.key);
    expect(keys).toEqual(['dashboard', 'expenses']);
    expect(visibleFinanceSections(createCan([]))).toEqual([]);
    expect(canSeeTreasury(createCan([Permissions.purchaseRequest]))).toBe(true);
    expect(canSeeTreasury(createCan([Permissions.expenseSubmit]))).toBe(false);
    const nav = (perms: string[]) => visibleNavItems(createCan(perms)).map((i) => i.key);
    expect(nav([Permissions.expenseSubmit])).toContain('finance');
    expect(nav([])).not.toContain('finance');
    expect(projectTabs(project(), createCan([Permissions.quoteRead]))).toContain('treasury');
  });
});

describe('document helpers', () => {
  it('computes badges, amounts due and overdue invoices', () => {
    expect(statusTone('rejected')).toBe('error');
    expect(statusTone('issued')).toBe('brand');
    expect(statusTone('paid')).toBe('success');
    expect(statusTone('draft')).toBe('gray');
    expect(
      amountDue({
        totals: { net_cents: 0, vat_cents: 0, gross_cents: 1000, breakdown: [] },
        paid_cents: 300,
        credited_cents: 200,
      }),
    ).toBe(500);
    expect(amountDue({})).toBe(0);
    const late = invoice({ status: 'issued', due_date: '2026-01-01' });
    expect(isOverdue(late, '2026-02-01')).toBe(true);
    expect(isOverdue(late, '2025-12-01')).toBe(false);
    expect(isOverdue({ ...late, kind: 'credit_note' }, '2026-02-01')).toBe(false);
    expect(isOverdue({ ...late, status: 'paid' }, '2026-02-01')).toBe(false);
  });

  it('keeps adjustment lines negative', () => {
    const rows = rowsFromLines([
      {
        kind: 'adjustment',
        description: 'Remise',
        quantity: -1000,
        unit_price_cents: 500,
        vat_rate_bp: 2000,
      },
    ]);
    expect(rows[0]).toMatchObject({ adjustment: true, quantity: '1' });
    expect(rowNet(rows[0] ?? emptyRow())).toBe(-500);
    expect(rowsToLines(rows).lines[0]).toMatchObject({
      kind: 'adjustment',
      quantity: -1000,
      discount_bp: 0,
    });
  });

  it('round-trips lines and validates rows', () => {
    const rows = rowsFromLines([
      {
        description: 'A',
        quantity: 2500,
        unit_price_cents: 1050,
        vat_rate_bp: 550,
        discount_bp: 1000,
      },
    ]);
    expect(rows[0]).toMatchObject({
      quantity: '2,5',
      unitPrice: '10,50',
      discount: '10',
      vatRate: 550,
    });
    expect(rowNet(rows[0] ?? emptyRow())).toBe(2363);
    expect(previewTotals(rows).gross_cents).toBe(2363 + 130);
    const bad = {
      ...emptyRow(),
      description: ' ',
      quantity: '0',
      unitPrice: 'x',
      discount: '200',
      unit: 'u'.repeat(17),
    };
    expect(rowNet(bad)).toBeUndefined();
    expect(rowsToLines([bad]).errors).toEqual({
      'lines[0].description': 'required',
      'lines[0].quantity': 'quantity',
      'lines[0].unit_price_cents': 'amount',
      'lines[0].discount_bp': 'percent',
      'lines[0].unit': 'max',
    });
    const ok = rowsToLines([{ ...emptyRow('en'), description: 'B', unitPrice: '3', itemId: 'it' }]);
    expect(ok.lines[0]).toEqual({
      description: 'B',
      quantity: 1000,
      unit: undefined,
      unit_price_cents: 300,
      vat_rate_bp: 2000,
      discount_bp: 0,
      item_id: 'it',
    });
  });

  it('validates quotes and invoices', () => {
    const v = docValues(undefined);
    expect(docInput('quote', v).errors).toEqual({
      site_id: 'required',
      'lines[0].description': 'required',
      'lines[0].unit_price_cents': 'amount',
    });
    const filled = {
      ...v,
      site_id: 'paris',
      rows: [{ ...v.rows[0], description: 'X', unitPrice: '10', vatRate: 0 }],
    } as typeof v;
    expect(docInput('quote', filled).input).toMatchObject({
      site_id: 'paris',
      valid_until: v.valid_until,
    });
    expect(docInput('quote', { ...filled, valid_until: 'x' }).errors).toEqual({
      valid_until: 'datetime',
    });
    expect(docInput('invoice', filled).errors).toEqual({ vat_exemption_reason: 'required' });
    expect(
      docInput('invoice', {
        ...filled,
        payment_terms_days: '90',
        service_date: 'x',
        vat_exemption_reason: 'Art. 261',
      }).errors,
    ).toEqual({ payment_terms_days: 'terms', service_date: 'datetime' });
    const inv = docInput('invoice', {
      ...filled,
      payment_terms_days: '30',
      vat_exemption_reason: 'Art. 261',
    });
    expect(inv.input).toMatchObject({ payment_terms_days: 30, operation_category: 'services' });
    expect(docValues(invoice({ payment_terms_days: 15 })).payment_terms_days).toBe('15');
  });

  it('validates parties', () => {
    expect(splitEmails('a@b.fr, c@d.fr;e@f.fr')).toHaveLength(3);
    const v = partyValues();
    expect(partyInput(v).errors).toEqual({ name: 'required' });
    expect(
      partyInput({
        ...v,
        name: 'n',
        siren: '1',
        siret: '2',
        emails: 'x',
        phone: '?',
        payment_terms_days: '61',
        country: 'FRA',
      }).errors,
    ).toEqual({
      siren: 'siren',
      siret: 'siret',
      emails: 'email',
      phone: 'phone',
      payment_terms_days: 'terms',
      country: 'country',
    });
    expect(
      partyInput({ ...v, name: 'n', emails: 'a@a.fr b@a.fr c@a.fr d@a.fr e@a.fr f@a.fr' }).errors
        .emails,
    ).toBe('emails_count');
    const ok = partyInput({
      ...v,
      name: ' EPITA ',
      siret: '123 456 789 00012',
      vat_number: 'fr 12',
      payment_terms_days: '30',
      country: 'fr',
    });
    expect(ok.input).toMatchObject({
      name: 'EPITA',
      siret: '12345678900012',
      vat_number: 'FR12',
      payment_terms_days: 30,
      address: { country: 'FR' },
    });
  });
});
