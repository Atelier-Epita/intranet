import { describe, expect, it } from 'vitest';
import { invoiceRequest } from './invoiceForm';

describe('invoiceRequest', () => {
  const base = {
    mode: 'full' as const,
    deposit: '30',
    quantities: {},
    service_date: '',
    notes: '',
  };
  const left = { L1: 2, L2: 5 };

  it('builds a full invoice with optional date and notes', () => {
    expect(invoiceRequest(base, left).input).toEqual({ mode: 'full' });
    expect(
      invoiceRequest({ ...base, service_date: '2026-03-01', notes: ' Merci ' }, left).input,
    ).toEqual({ mode: 'full', service_date: '2026-03-01', notes: 'Merci' });
    expect(invoiceRequest({ ...base, service_date: 'x' }, left).errors).toEqual({
      service_date: 'date',
    });
  });

  it('builds a deposit invoice', () => {
    expect(invoiceRequest({ ...base, mode: 'deposit' }, left).input).toEqual({
      mode: 'deposit',
      deposit_bp: 3000,
    });
    expect(invoiceRequest({ ...base, mode: 'deposit', deposit: '0' }, left).errors).toEqual({
      deposit: 'percent',
    });
    expect(invoiceRequest({ ...base, mode: 'deposit', deposit: '101' }, left).errors).toEqual({
      deposit: 'percent',
    });
  });

  it('builds a delivery invoice from the quantities left', () => {
    expect(
      invoiceRequest({ ...base, mode: 'delivery', quantities: { L1: '2', L2: '' } }, left).input,
    ).toEqual({ mode: 'delivery', lines: [{ line_id: 'L1', quantity: 2 }] });
    expect(invoiceRequest({ ...base, mode: 'delivery', quantities: {} }, left).errors).toEqual({
      quantities: 'required',
    });
    expect(
      invoiceRequest({ ...base, mode: 'delivery', quantities: { L1: '3', L2: '1.5' } }, left)
        .errors,
    ).toEqual({ 'quantities.L1': 'quantity_range', 'quantities.L2': 'quantity_range' });
  });
});
