import { describe, expect, it } from 'vitest';
import type { Connection } from '../../api/bank';
import { line, purchase } from '../../test/financeFixtures';
import { connectionInput } from './BankConnectionForm';
import { consentState } from './BankConnections';
import { consumedPercent } from './BudgetBar';
import { budgetInput } from './BudgetForm';
import { expenseInput } from './ExpenseForm';
import { confidence } from './MatchList';
import { purchaseTimeline } from './PurchaseDetailPage';
import { purchaseInput, purchaseValues } from './PurchaseForm';
import { receiptLines, remainingMilli } from './PurchaseReceiveForm';
import { paymentInput, paymentValues, withSingleAllocation } from './paymentForm';
import { settingsErrors, validIban } from './SettingsPage';

describe('payment, purchase, expense, budget, bank and settings helpers', () => {
  it('validates payments and their allocations', () => {
    const v = paymentValues({ allocation: { kind: 'invoice', id: 'I1', amount_cents: 1000 } });
    expect(v.incoming).toBe(true);
    expect(paymentInput('paris', { ...v, fees: '1' }).errors).toEqual({
      allocations: 'allocation_sum',
    });
    expect(paymentInput('paris', withSingleAllocation({ ...v, fees: '1' })).input).toMatchObject({
      amount_cents: 1000,
      fees_cents: 100,
      allocations: [{ amount_cents: 1100 }],
    });
    expect(
      paymentInput('', {
        ...v,
        date: '',
        amount: '',
        allocations: [{ ...v.allocations[0], id: '', amount: '' }],
      } as typeof v).errors,
    ).toEqual({
      site_id: 'required',
      date: 'datetime',
      amount_cents: 'amount',
      'allocations[0].id': 'required',
      'allocations[0].amount_cents': 'amount',
    });
    const out = paymentInput('paris', {
      ...paymentValues({ allocation: { kind: 'expense', id: 'E1', amount_cents: 500 } }),
      fees: '9',
    });
    expect(out.input).toMatchObject({ incoming: false, fees_cents: undefined });
    expect(withSingleAllocation({ ...v, amount: 'x' })).toEqual({ ...v, amount: 'x' });
  });

  it('validates purchases and builds the timeline', () => {
    const v = purchaseValues();
    expect(purchaseInput(v).errors).toMatchObject({ site_id: 'required', title: 'required' });
    const ok = purchaseInput({ ...purchaseValues(purchase()), account: '606300' });
    expect(ok.input).toMatchObject({
      title: 'Filament PLA',
      account: '606300',
      lines: [{ item_id: 'item-1' }],
    });
    expect(
      purchaseInput({ ...purchaseValues(purchase()), account: '401', rows: [] }).errors,
    ).toEqual({ account: 'account', lines: 'count' });
    expect(purchaseTimeline(purchase()).map((s) => s.status)).toEqual([
      'demande',
      'approuvee',
      'commandee',
      'recue',
      'facturee',
      'payee',
    ]);
    expect(
      purchaseTimeline(purchase({ status: 'refusee', approved_at: 'x' })).map((s) => s.status),
    ).toEqual(['demande', 'refusee']);
    expect(
      purchaseTimeline(purchase({ status: 'annulee', approved_at: '2026-10-02T00:00:00Z' })).map(
        (s) => s.status,
      ),
    ).toEqual(['demande', 'approuvee', 'annulee']);
    const partial = purchaseTimeline(
      purchase({
        status: 'partiellement_recue',
        receipts: [{ seq: 1, received_by: 'kc-1', received_at: '2026-10-03T00:00:00Z', lines: [] }],
      }),
    );
    expect(partial.map((s) => s.status)).toContain('partiellement_recue');
    expect(partial.find((s) => s.status === 'partiellement_recue')?.at).toBe(
      '2026-10-03T00:00:00Z',
    );
  });

  it('validates partial receipts', () => {
    const lines = [
      { ...line, id: 'L1', quantity: 2000, received_milli: 500 },
      { ...line, id: 'L2', quantity: 1000, received_milli: 1000 },
      { ...line, quantity: 1000 },
    ];
    expect(remainingMilli({ ...line, quantity: 2000, received_milli: 500 })).toBe(1500);
    expect(receiptLines(lines, { L1: '1,5' })).toEqual({
      lines: [{ line_id: 'L1', quantity_milli: 1500 }],
      errors: {},
    });
    expect(receiptLines(lines, { L1: '2' }).errors).toEqual({ L1: 'range' });
    expect(receiptLines(lines, { L1: 'x' }).errors).toEqual({ L1: 'range' });
    expect(receiptLines(lines, { L1: '0' }).errors).toEqual({ lines: 'required' });
    expect(receiptLines(lines, {}).errors).toEqual({ lines: 'required' });
  });

  it('validates expense claims and budgets', () => {
    const base = {
      site_id: 'paris',
      project_id: '',
      title: 'T',
      date: '2026-01-01',
      category: 'repas' as const,
      amount: '10',
      vat: '',
    };
    expect(expenseInput(base, ['f1']).input).toMatchObject({
      amount_cents: 1000,
      vat_cents: 0,
      receipt_file_ids: ['f1'],
    });
    expect(
      expenseInput({ ...base, site_id: '', title: '', date: '2999-01-01', amount: '0', vat: '20' })
        .errors,
    ).toEqual({
      site_id: 'required',
      title: 'required',
      date: 'past',
      amount_cents: 'amount',
    });
    expect(expenseInput({ ...base, vat: '11' }).errors).toEqual({ vat_cents: 'amount' });
    expect(
      budgetInput({
        site_id: '',
        project_id: '',
        name: '',
        fiscal_year: '26',
        amount: 'x',
        notes: '',
      }).errors,
    ).toEqual({
      site_id: 'required',
      name: 'required',
      fiscal_year: 'invalid',
      amount_cents: 'amount',
    });
    expect(
      budgetInput({
        site_id: 'paris',
        project_id: 'p',
        name: 'B',
        fiscal_year: '2026',
        amount: '',
        notes: ' ',
      }).input,
    ).toEqual({
      site_id: 'paris',
      project_id: 'p',
      name: 'B',
      fiscal_year: 2026,
      amount_cents: 0,
      notes: undefined,
    });
    expect(
      consumedPercent({
        id: 'b',
        version: 1,
        site_id: 'p',
        name: 'n',
        fiscal_year: 1,
        amount_cents: 0,
        consumption: { committed_cents: 5 },
      }),
    ).toBe(100);
    expect(consumedPercent({ id: 'b', version: 1, site_id: 'p', name: 'n', fiscal_year: 1 })).toBe(
      0,
    );
  });

  it('validates bank connections and consent states', () => {
    const v = {
      site_id: '',
      provider: 'wise' as const,
      name: '',
      token: '',
      institution: '',
      country: '',
    };
    expect(connectionInput(v).errors).toEqual({
      site_id: 'required',
      name: 'required',
      token: 'required',
    });
    expect(connectionInput({ ...v, site_id: 'p', name: 'W', token: ' t ' }).input).toEqual({
      site_id: 'p',
      provider: 'wise',
      name: 'W',
      token: 't',
      institution: undefined,
    });
    expect(
      connectionInput({ ...v, site_id: 'p', name: 'E', provider: 'enablebanking' }).errors,
    ).toEqual({ institution: 'required', country: 'country' });
    expect(
      connectionInput({
        ...v,
        site_id: 'p',
        name: 'M',
        provider: 'mock',
        institution: 'LCL',
        country: 'fr',
      }).input?.institution,
    ).toEqual({ name: 'LCL', country: 'FR' });
    const c = { status: 'active', expires_at: '2026-10-10T00:00:00Z' } as Connection;
    const now = new Date('2026-10-07T00:00:00Z').getTime();
    expect(consentState(c, now)).toBe('expiring');
    expect(consentState(c, now - 30 * 86_400_000)).toBe('ok');
    expect(consentState(c, now + 30 * 86_400_000)).toBe('expired');
    expect(consentState({ ...c, status: 'expired' })).toBe('expired');
    expect(consentState({ ...c, expires_at: undefined })).toBe('ok');
    expect(confidence(100)).toBe('high');
    expect(confidence(50)).toBe('medium');
    expect(confidence(10)).toBe('low');
  });

  it('validates the finance settings', () => {
    expect(validIban('FR7630006000011234567890189')).toBe(true);
    expect(validIban('FR7630006000011234567890188')).toBe(false);
    expect(validIban('nope')).toBe(false);
    expect(
      settingsErrors({ iban: 'FR00 1234', payment_terms_days: 90, accounts: { bank: '51x' } }),
    ).toEqual({
      iban: 'iban',
      payment_terms_days: 'terms',
      'accounts.bank': 'account',
    });
    expect(settingsErrors({})).toEqual({});
  });
});
