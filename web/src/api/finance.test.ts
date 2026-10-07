import { afterEach, describe, expect, it, vi } from 'vitest';
import { mockApi, noContent, page } from '../test/app';
import * as bank from './bank';
import * as fin from './finance';
import * as ops from './financeOps';

afterEach(() => vi.unstubAllGlobals());

const pdf = () => new Response('x', { headers: { 'Content-Disposition': 'filename="a.pdf"' } });

describe('finance API', () => {
  it('maps parties, quotes and invoices to their endpoints', async () => {
    const api = mockApi({
      'GET /v1/finance/settings': {},
      'PUT /v1/finance/settings': (c: { body: unknown }) => c.body,
      'GET /v1/finance/customers': page([]),
      'GET /v1/finance/suppliers/S1': { id: 'S1' },
      'POST /v1/finance/customers': { id: 'C1' },
      'PUT /v1/finance/customers/C1': { id: 'C1' },
      'DELETE /v1/finance/customers/C1': noContent(),
      'GET /v1/finance/quotes': page([]),
      'GET /v1/finance/quotes/Q1': { id: 'Q1' },
      'POST /v1/finance/quotes': { id: 'Q1' },
      'PATCH /v1/finance/quotes/Q1': { id: 'Q1' },
      'DELETE /v1/finance/quotes/Q1': noContent(),
      'POST /v1/finance/quotes/Q1/status': { id: 'Q1' },
      'POST /v1/finance/quotes/Q1/convert': { quote: {}, invoice: {} },
      'GET /v1/finance/quotes/Q1/pdf': pdf,
      'GET /v1/finance/invoices': page([]),
      'GET /v1/finance/invoices/I1': { id: 'I1' },
      'POST /v1/finance/invoices': { id: 'I1' },
      'PATCH /v1/finance/invoices/I1': { id: 'I1' },
      'DELETE /v1/finance/invoices/I1': noContent(),
      'POST /v1/finance/invoices/I1/issue': { id: 'I1' },
      'POST /v1/finance/invoices/I1/archive': { id: 'I1' },
      'POST /v1/finance/invoices/I1/credit-notes': { id: 'A1' },
      'GET /v1/finance/invoices/I1/pdf': pdf,
      'GET /v1/finance/invoices/I1/facturx.xml': () => new Response('<x/>'),
    });
    await fin.getFinanceSettings();
    await fin.putFinanceSettings({ vat_number: 'FR1' });
    await fin.listParties('customers', { q: 'ep', kind: 'entreprise', limit: 5 });
    expect(api.calls[2]?.query.get('q')).toBe('ep');
    expect(api.calls[2]?.query.get('limit')).toBe('5');
    await fin.getParty('suppliers', 'S1');
    await fin.createParty('customers', { kind: 'entreprise', name: 'A' });
    await fin.updateParty('customers', 'C1', { kind: 'entreprise', name: 'B' });
    await fin.deleteParty('customers', 'C1');
    await fin.listQuotes({ status: 'brouillon', site: 'paris' });
    expect(api.find('GET /v1/finance/quotes')[0]?.query.get('status')).toBe('brouillon');
    await fin.getQuote('Q1');
    await fin.createQuote({ site_id: 'paris', valid_until: '2026-11-01' });
    await fin.updateQuote('Q1', { site_id: 'paris', valid_until: '2026-11-01' });
    await fin.deleteQuote('Q1');
    await fin.changeQuoteStatus('Q1', 'envoye');
    expect(api.find('POST /v1/finance/quotes/Q1/status')[0]?.body).toEqual({ status: 'envoye' });
    await fin.convertQuote('Q1');
    expect((await fin.quotePdf('Q1')).filename).toBe('a.pdf');
    await fin.listInvoices({ kind: 'avoir' });
    await fin.getInvoice('I1');
    await fin.createInvoice({ site_id: 'paris' });
    await fin.updateInvoice('I1', { site_id: 'paris' });
    await fin.deleteInvoice('I1');
    await fin.issueInvoice('I1');
    await fin.archiveInvoice('I1');
    await fin.createCreditNote('I1', { reason: 'erreur' });
    await fin.invoicePdf('I1');
    expect((await fin.invoiceFacturX('I1')).filename).toBe('facture-I1.xml');
    expect(fin.financeArn('paris', 'expense', 'E1')).toBe('atl:finance:paris:expense/E1');
  });

  it('maps payments, purchases, expenses, budgets and accounting', async () => {
    const api = mockApi({
      'GET /v1/finance/payments': page([]),
      'POST /v1/finance/payments': { id: 'P1' },
      'GET /v1/finance/bank-transactions': page([]),
      'POST /v1/finance/bank-transactions/T1/confirm': { id: 'P1' },
      'POST /v1/finance/bank-transactions/T1/ignore': noContent(),
      'GET /v1/finance/purchases': page([]),
      'GET /v1/finance/purchases/PU1': { id: 'PU1' },
      'POST /v1/finance/purchases': { id: 'PU1' },
      'PATCH /v1/finance/purchases/PU1': { id: 'PU1' },
      'POST /v1/finance/purchases/PU1/approve': { id: 'PU1' },
      'POST /v1/finance/purchases/PU1/receive': { id: 'PU1' },
      'POST /v1/finance/purchases/PU1/invoice': { id: 'PU1' },
      'GET /v1/finance/expenses': page([]),
      'GET /v1/finance/expenses/E1': { id: 'E1' },
      'POST /v1/finance/expenses': { id: 'E1' },
      'PATCH /v1/finance/expenses/E1': { id: 'E1' },
      'DELETE /v1/finance/expenses/E1': noContent(),
      'POST /v1/finance/expenses/E1/submit': { id: 'E1' },
      'POST /v1/finance/expenses/E1/refuse': { id: 'E1' },
      'GET /v1/finance/budgets': page([]),
      'POST /v1/finance/budgets': { id: 'B1' },
      'PATCH /v1/finance/budgets/B1': { id: 'B1' },
      'DELETE /v1/finance/budgets/B1': noContent(),
      'GET /v1/finance/journal': page([]),
      'GET /v1/finance/exports/fec': () => new Response('FEC'),
    });
    await ops.listPayments({ site: 'paris', document: 'I1' });
    expect(api.calls[0]?.query.get('document')).toBe('I1');
    await ops.recordPayment({
      site_id: 'paris',
      date: '2026-10-01',
      method: 'cheque',
      amount_cents: 1,
      allocations: [],
    });
    await ops.listMatchTransactions({ site: 'paris', status: 'suggere' });
    await ops.confirmMatch('T1');
    expect(api.find('POST /v1/finance/bank-transactions/T1/confirm')[0]?.body).toEqual({});
    await ops.ignoreMatch('T1');
    await ops.listPurchases({ mine: false, status: 'demande' });
    expect(api.find('GET /v1/finance/purchases')[0]?.query.has('mine')).toBe(false);
    await ops.getPurchase('PU1');
    await ops.requestPurchase({ site_id: 'paris', title: 't', lines: [] });
    await ops.updatePurchase('PU1', { site_id: 'paris', title: 't', lines: [] });
    await ops.movePurchase('PU1', 'approve', 'ok');
    expect(api.find('POST /v1/finance/purchases/PU1/approve')[0]?.body).toEqual({ comment: 'ok' });
    await ops.receivePurchase('PU1');
    expect(api.find('POST /v1/finance/purchases/PU1/receive')[0]?.body).toBeUndefined();
    await ops.receivePurchase('PU1', [{ line_id: '1', quantity_milli: 500 }]);
    expect(api.find('POST /v1/finance/purchases/PU1/receive')[1]?.body).toEqual({
      lines: [{ line_id: '1', quantity_milli: 500 }],
    });
    await ops.attachPurchaseInvoice('PU1', { reference: 'R', date: '2026-10-01' });
    await ops.listExpenses({ mine: true });
    expect(api.find('GET /v1/finance/expenses')[0]?.query.get('mine')).toBe('true');
    await ops.getExpense('E1');
    const input = {
      site_id: 'paris',
      title: 't',
      date: '2026-10-01',
      category: 'repas' as const,
      amount_cents: 1,
    };
    await ops.createExpense(input);
    await ops.updateExpense('E1', input);
    await ops.deleteExpense('E1');
    await ops.moveExpense('E1', 'submit');
    await ops.moveExpense('E1', 'refuse', 'non');
    await ops.listBudgets({ year: 2026 });
    await ops.createBudget({ site_id: 'paris', name: 'b', fiscal_year: 2026 });
    await ops.updateBudget('B1', { site_id: 'paris', name: 'b', fiscal_year: 2026 });
    await ops.deleteBudget('B1');
    await ops.listJournal({ site: 'paris', year: 2026, journal: 'VE' });
    const fec = await ops.exportFec('paris', 2026);
    expect(fec.filename).toBe('FEC-paris-2026.txt');
    expect(api.find('GET /v1/finance/exports/fec')[0]?.query.get('year')).toBe('2026');
  });
});

describe('bank API', () => {
  it('maps connections, accounts and transactions', async () => {
    const api = mockApi({
      'GET /v1/bank/connections': page([]),
      'POST /v1/bank/connections': { id: 'CN1' },
      'DELETE /v1/bank/connections/CN1': noContent(),
      'GET /v1/bank/connections/CN1/callback': { id: 'CN1' },
      'POST /v1/bank/connections/CN1/sync': { accounts: 1, imported: 2 },
      'GET /v1/bank/accounts': page([]),
      'GET /v1/bank/transactions': page([]),
    });
    await bank.listConnections({ site: 'paris' });
    await bank.createConnection({ site_id: 'paris', provider: 'mock', name: 'n' });
    await bank.deleteConnection('CN1');
    await bank.completeConnection('CN1', { code: 'c', state: 'CN1.x' });
    expect(api.find('GET /v1/bank/connections/CN1/callback')[0]?.query.get('state')).toBe('CN1.x');
    expect(await bank.syncConnection('CN1')).toEqual({ accounts: 1, imported: 2 });
    await bank.listAccounts({ connection: 'CN1' });
    await bank.listTransactions({ direction: 'debit', from: '2026-01-01' });
    expect(api.find('GET /v1/bank/transactions')[0]?.query.get('direction')).toBe('debit');
    expect(bank.connectionIdFromState('01ABC.rnd')).toBe('01ABC');
    expect(bank.connectionIdFromState('nodot')).toBeUndefined();
  });
});
