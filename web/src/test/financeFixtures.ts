import type { BankAccount, BankTransaction, Connection } from '../api/bank';
import type { ReceivedInvoice } from '../api/eInvoicing';
import type {
  Budget,
  Expense,
  JournalEntry,
  MatchTransaction,
  Payment,
  Purchase,
} from '../api/financeOpsTypes';
import type { Invoice, Party, Quote } from '../api/financeTypes';
import { Permissions } from '../lib/permissions';
import { page } from './app';
import { sites } from './fixtures';

export const totals = {
  net_cents: 10000,
  vat_cents: 2000,
  gross_cents: 12000,
  breakdown: [{ rate_bp: 2000, base_cents: 10000, vat_cents: 2000 }],
};

export const line = {
  description: 'Découpe laser',
  quantity: 2000,
  unit: 'h',
  unit_price_cents: 5000,
  vat_rate_bp: 2000,
  discount_bp: 0,
  net_cents: 10000,
  vat_cents: 2000,
};

export function party(o: Partial<Party> = {}): Party {
  return {
    id: 'C1',
    version: 1,
    kind: 'company',
    name: 'EPITA',
    siret: '12345678900012',
    emails: ['compta@epita.fr'],
    account_code: 'C0001',
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
    ...o,
  };
}

export function quote(o: Partial<Quote> = {}): Quote {
  return {
    id: 'Q1',
    version: 1,
    site_id: 'paris',
    customer_id: 'C1',
    subject: 'Atelier',
    lines: [line],
    valid_until: '2026-11-01',
    status: 'draft',
    number: 'D-PARIS-2026-0001',
    totals,
    created_at: '2026-10-01T00:00:00Z',
    ...o,
  };
}

export function invoice(o: Partial<Invoice> = {}): Invoice {
  return {
    id: 'I1',
    version: 1,
    kind: 'invoice',
    site_id: 'paris',
    customer_id: 'C1',
    subject: 'Atelier',
    lines: [line],
    status: 'draft',
    totals,
    paid_cents: 0,
    credited_cents: 0,
    ...o,
  };
}

export function issued(o: Partial<Invoice> = {}): Invoice {
  return invoice({
    status: 'issued',
    number: 'F-PARIS-2026-0001',
    issue_date: '2026-09-01',
    due_date: '2026-09-30',
    pdf: { state: 'ready', facturx: true },
    mentions: [{ code: 'penalties', text: 'Pénalités de retard : 3 fois le taux légal.' }],
    ...o,
  });
}

export function payment(o: Partial<Payment> = {}): Payment {
  return {
    id: 'P1',
    site_id: 'paris',
    date: '2026-10-02',
    method: 'transfer',
    incoming: true,
    amount_cents: 12000,
    allocations: [{ kind: 'invoice', id: 'I1', amount_cents: 12000 }],
    created_at: '2026-10-02T00:00:00Z',
    ...o,
  };
}

export function matchTx(o: Partial<MatchTransaction> = {}): MatchTransaction {
  return {
    id: 'T1',
    account_id: 'A1',
    site_id: 'paris',
    amount_cents: 12000,
    currency: 'EUR',
    booking_date: '2026-10-03',
    counterparty: 'EPITA',
    remittance: 'F-PARIS-2026-0001',
    status: 'suggested',
    suggestions: [
      {
        kind: 'invoice',
        id: 'I1',
        reference: 'F-PARIS-2026-0001',
        amount_cents: 12000,
        score: 100,
        reason: 'amount+number',
      },
    ],
    ...o,
  };
}

export function purchase(o: Partial<Purchase> = {}): Purchase {
  return {
    id: 'PU1',
    version: 1,
    site_id: 'paris',
    title: 'Filament PLA',
    lines: [{ ...line, id: 'L1', item_id: 'item-1', description: 'PLA noir' }],
    status: 'requested',
    totals,
    requested_by: 'kc-2',
    created_at: '2026-10-01T10:00:00Z',
    ...o,
  };
}

export function received(o: Partial<ReceivedInvoice> = {}): ReceivedInvoice {
  return {
    id: 'R1',
    version: 1,
    status: 'received',
    credit_note: false,
    file_id: 'F1',
    events: [],
    received_at: '2026-10-05T08:00:00Z',
    updated_at: '2026-10-05T08:00:00Z',
    invoice: {
      number: 'FA-77',
      issue_date: '2026-10-04',
      due_date: '2026-11-04',
      currency: 'EUR',
      seller: { name: 'Plastiques SARL', siren: '552100554' },
      lines: [
        { description: 'Filament PLA', quantity: '2.000', vat_rate: '20.00', net_cents: 10000 },
      ],
      net_cents: 10000,
      vat_cents: 2000,
      gross_cents: 12000,
      due_cents: 12000,
    },
    ...o,
  };
}

export function expense(o: Partial<Expense> = {}): Expense {
  return {
    id: 'E1',
    version: 1,
    site_id: 'paris',
    title: 'Train Lyon',
    date: '2026-10-01',
    category: 'travel',
    amount_cents: 4500,
    vat_cents: 0,
    receipt_file_ids: [],
    requester_id: 'kc-2',
    status: 'submitted',
    created_at: '2026-10-01T10:00:00Z',
    ...o,
  };
}

export function budget(o: Partial<Budget> = {}): Budget {
  return {
    id: 'B1',
    version: 1,
    site_id: 'paris',
    name: 'Fonctionnement',
    fiscal_year: 2026,
    amount_cents: 100000,
    consumption: {
      committed_cents: 25000,
      paid_cents: 10000,
      revenue_cents: 0,
      remaining_cents: 75000,
    },
    ...o,
  };
}

export const journalEntry: JournalEntry = {
  id: 'J1',
  site_id: 'paris',
  fiscal_year: 2026,
  journal: 'VE',
  number: 1,
  date: '2026-09-01',
  piece_ref: 'F-PARIS-2026-0001',
  label: 'Facture EPITA',
  lines: [
    {
      account: '411000',
      aux_account: 'C0001',
      label: 'EPITA',
      debit_cents: 12000,
      credit_cents: 0,
    },
    { account: '706000', account_label: 'Prestations', debit_cents: 0, credit_cents: 10000 },
  ],
};

export function connection(o: Partial<Connection> = {}): Connection {
  return {
    id: 'CN1',
    site_id: 'paris',
    provider: 'mock',
    name: 'Compte LCL',
    status: 'active',
    created_by: 'kc-1',
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
    ...o,
  };
}

export const account: BankAccount = {
  id: 'A1',
  site_id: 'paris',
  connection_id: 'CN1',
  provider: 'mock',
  name: 'Compte courant',
  iban_masked: '•••• 5Z02',
  currency: 'EUR',
  balance: { amount_cents: 123456, currency: 'EUR', type: 'CLBD', at: '2026-10-01T00:00:00Z' },
  status: 'active',
  last_sync_at: '2026-10-01T00:00:00Z',
};

export const bankTx: BankTransaction = {
  id: 'BT1',
  site_id: 'paris',
  account_id: 'A1',
  connection_id: 'CN1',
  booking_date: '2026-10-03',
  amount_cents: -4500,
  currency: 'EUR',
  counterparty: 'SNCF',
  remittance: 'Billet',
};

/** Routes shared by most finance pages. */
export const financeBase = {
  'GET /v1/authz/settings/sites': page(sites),
};

/** Every finance permission (treasurer). */
export const TREASURER = Object.values(Permissions).filter((p) => p.startsWith('finance.'));
