import { describe, expect, it } from 'vitest';
import { mockApi } from '../test/app';
import { expectRequests } from '../test/endpoints';
import * as bank from './bank';
import * as fin from './finance';
import * as ops from './financeOps';

const F = '/v1/finance';

describe('finance API', () => {
  it('calls the party, quote and invoice endpoints', () => {
    const party = { kind: 'company', name: 'A' } as const;
    const quote = { site_id: 'paris', valid_until: '2026-11-01' };
    const invoice = { site_id: 'paris' };
    return expectRequests([
      [() => fin.getFinanceSettings(), `GET ${F}/settings`],
      [
        () => fin.putFinanceSettings({ vat_number: 'FR1' }),
        `PUT ${F}/settings`,
        { vat_number: 'FR1' },
      ],
      [
        () => fin.listParties('customers', { q: 'ep', kind: 'company', limit: 5 }),
        `GET ${F}/customers`,
        undefined,
        { q: 'ep', kind: 'company', limit: '5' },
      ],
      [() => fin.getParty('suppliers', 'S1'), `GET ${F}/suppliers/S1`],
      [() => fin.createParty('customers', party), `POST ${F}/customers`, party],
      [() => fin.updateParty('customers', 'C1', party), `PUT ${F}/customers/C1`, party],
      [() => fin.deleteParty('customers', 'C1'), `DELETE ${F}/customers/C1`],
      [
        () => fin.listQuotes({ status: 'draft', site: 'paris' }),
        `GET ${F}/quotes`,
        undefined,
        { status: 'draft', site: 'paris' },
      ],
      [() => fin.getQuote('Q1'), `GET ${F}/quotes/Q1`],
      [() => fin.createQuote(quote), `POST ${F}/quotes`, quote],
      [() => fin.updateQuote('Q1', quote), `PATCH ${F}/quotes/Q1`, quote],
      [() => fin.deleteQuote('Q1'), `DELETE ${F}/quotes/Q1`],
      [() => fin.changeQuoteStatus('Q1', 'sent'), `POST ${F}/quotes/Q1/status`, { status: 'sent' }],
      [() => fin.convertQuote('Q1'), `POST ${F}/quotes/Q1/convert`],
      [
        () => fin.listInvoices({ kind: 'credit_note' }),
        `GET ${F}/invoices`,
        undefined,
        { kind: 'credit_note' },
      ],
      [() => fin.getInvoice('I1'), `GET ${F}/invoices/I1`],
      [() => fin.createInvoice(invoice), `POST ${F}/invoices`, invoice],
      [() => fin.updateInvoice('I1', invoice), `PATCH ${F}/invoices/I1`, invoice],
      [() => fin.deleteInvoice('I1'), `DELETE ${F}/invoices/I1`],
      [() => fin.issueInvoice('I1', 2), `POST ${F}/invoices/I1/issue`, { version: 2 }],
      [() => fin.archiveInvoice('I1'), `POST ${F}/invoices/I1/archive`],
      [
        () => fin.createCreditNote('I1', { reason: 'erreur' }),
        `POST ${F}/invoices/I1/credit-notes`,
        { reason: 'erreur' },
      ],
    ]);
  });

  it('calls the payment, purchase, expense, budget and journal endpoints', () => {
    const payment = {
      site_id: 'paris',
      date: '2026-10-01',
      method: 'cheque' as const,
      amount_cents: 1,
      allocations: [],
    };
    const purchase = { site_id: 'paris', title: 't', lines: [] };
    const received = [{ line_id: '1', quantity_milli: 500 }];
    const supplierInvoice = { reference: 'R', date: '2026-10-01' };
    const expense = {
      site_id: 'paris',
      title: 't',
      date: '2026-10-01',
      category: 'meals' as const,
      amount_cents: 1,
    };
    const budget = { site_id: 'paris', name: 'b', fiscal_year: 2026 };
    const T1 = `${F}/bank-transactions/T1`;
    return expectRequests([
      [
        () => ops.listPayments({ site: 'paris', document: 'I1' }),
        `GET ${F}/payments`,
        undefined,
        { site: 'paris', document: 'I1' },
      ],
      [() => ops.recordPayment(payment), `POST ${F}/payments`, payment],
      [
        () => ops.listMatchTransactions({ site: 'paris', status: 'suggested' }),
        `GET ${F}/bank-transactions`,
        undefined,
        { site: 'paris', status: 'suggested' },
      ],
      [() => ops.confirmMatch('T1'), `POST ${T1}/confirm`, {}],
      [() => ops.ignoreMatch('T1'), `POST ${T1}/ignore`],
      [
        () => ops.reclassifyPage('paris', 'c'),
        `POST ${F}/bank-transactions/reclassify`,
        undefined,
        { site: 'paris', limit: '100', cursor: 'c' },
      ],
      [
        () => ops.listPurchases({ mine: false, status: 'requested' }),
        `GET ${F}/purchases`,
        undefined,
        { status: 'requested' },
      ],
      [() => ops.getPurchase('PU1'), `GET ${F}/purchases/PU1`],
      [() => ops.requestPurchase(purchase), `POST ${F}/purchases`, purchase],
      [() => ops.updatePurchase('PU1', purchase), `PATCH ${F}/purchases/PU1`, purchase],
      [
        () => ops.movePurchase('PU1', 'approve', { version: 1, comment: 'ok' }),
        `POST ${F}/purchases/PU1/approve`,
        { version: 1, comment: 'ok' },
      ],
      [() => ops.movePurchase('PU1', 'order'), `POST ${F}/purchases/PU1/order`],
      [() => ops.receivePurchase('PU1'), `POST ${F}/purchases/PU1/receive`],
      [
        () => ops.receivePurchase('PU1', received),
        `POST ${F}/purchases/PU1/receive`,
        { lines: received },
      ],
      [
        () => ops.attachPurchaseInvoice('PU1', supplierInvoice),
        `POST ${F}/purchases/PU1/invoice`,
        supplierInvoice,
      ],
      [() => ops.listExpenses({ mine: true }), `GET ${F}/expenses`, undefined, { mine: 'true' }],
      [() => ops.getExpense('E1'), `GET ${F}/expenses/E1`],
      [() => ops.createExpense(expense), `POST ${F}/expenses`, expense],
      [() => ops.updateExpense('E1', expense), `PATCH ${F}/expenses/E1`, expense],
      [() => ops.deleteExpense('E1'), `DELETE ${F}/expenses/E1`],
      [() => ops.moveExpense('E1', 'submit'), `POST ${F}/expenses/E1/submit`],
      [
        () => ops.moveExpense('E1', 'refuse', { version: 1, comment: 'non' }),
        `POST ${F}/expenses/E1/refuse`,
        { version: 1, comment: 'non' },
      ],
      [() => ops.listBudgets({ year: 2026 }), `GET ${F}/budgets`, undefined, { year: '2026' }],
      [() => ops.createBudget(budget), `POST ${F}/budgets`, budget],
      [() => ops.updateBudget('B1', budget), `PATCH ${F}/budgets/B1`, budget],
      [() => ops.deleteBudget('B1'), `DELETE ${F}/budgets/B1`],
      [
        () => ops.listJournal({ site: 'paris', year: 2026, journal: 'VE' }),
        `GET ${F}/journal`,
        undefined,
        { site: 'paris', year: '2026', journal: 'VE' },
      ],
    ]);
  });

  it('tries another layout of a draft', async () => {
    const api = mockApi({
      [`GET ${F}/quotes/Q1/pdf`]: () => new Response('x'),
      [`GET ${F}/invoices/I1/pdf`]: () => new Response('x'),
    });
    await fin.quotePdf('Q1', { options: 'summary', images: false });
    await fin.invoicePdf('I1', { personalization: true });
    expect(api.calls.map((c) => c.query.toString())).toEqual([
      'options=summary&images=false',
      'personalization=true',
    ]);
  });

  it('downloads documents and exports uncached, naming files after the response', async () => {
    const m = mockApi({
      [`GET ${F}/quotes/Q1/pdf`]: () =>
        new Response('x', { headers: { 'Content-Disposition': 'filename="a.pdf"' } }),
      [`GET ${F}/invoices/I1/pdf`]: () => new Response('x'),
      [`GET ${F}/invoices/I1/facturx.xml`]: () => new Response('<x/>'),
      [`GET ${F}/exports/fec`]: () => new Response('FEC'),
    });
    expect((await fin.quotePdf('Q1')).filename).toBe('a.pdf');
    expect((await fin.invoicePdf('I1')).filename).toBe('invoice-I1.pdf');
    expect((await fin.invoiceFacturX('I1')).filename).toBe('invoice-I1.xml');
    expect((await ops.exportFec('paris', 2026)).filename).toBe('FEC-paris-2026.txt');
    expect(m.calls[3]?.query.get('year')).toBe('2026');
    expect(m.fn.mock.calls.every(([, init]) => init?.cache === 'no-store')).toBe(true);
  });

  it('builds ARNs', () => {
    expect(fin.financeArn('paris', 'expense', 'E1')).toBe('atl:finance:paris:expense/E1');
  });
});

describe('bank API', () => {
  it('calls the connection, account and transaction endpoints', () => {
    const connection = { site_id: 'paris', provider: 'mock', name: 'n' } as const;
    const C = '/v1/bank/connections';
    return expectRequests([
      [() => bank.listConnections({ site: 'paris' }), `GET ${C}`, undefined, { site: 'paris' }],
      [() => bank.createConnection(connection), `POST ${C}`, connection],
      [() => bank.deleteConnection('CN1'), `DELETE ${C}/CN1`],
      [
        () => bank.completeConnection('CN1', { code: 'c', state: 'CN1.x' }),
        `GET ${C}/CN1/callback`,
        undefined,
        { code: 'c', state: 'CN1.x' },
      ],
      [() => bank.syncConnection('CN1'), `POST ${C}/CN1/sync`],
      [
        () => bank.listAccounts({ connection: 'CN1' }),
        'GET /v1/bank/accounts',
        undefined,
        { connection: 'CN1' },
      ],
      [
        () => bank.listTransactions({ direction: 'debit', from: '2026-01-01' }),
        'GET /v1/bank/transactions',
        undefined,
        { direction: 'debit', from: '2026-01-01' },
      ],
    ]);
  });

  it('reads the connection of a consent state', () => {
    expect(bank.connectionIdFromState('01ABC.rnd')).toBe('01ABC');
    expect(bank.connectionIdFromState('nodot')).toBeUndefined();
  });
});
