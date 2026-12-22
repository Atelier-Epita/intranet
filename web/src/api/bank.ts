import { enc, http, listPage, request, type Signal } from './client';
import type { PageParams } from './types';

/** Bank-sync API (`services/bank-sync/openapi.yaml`). */
const BASE = '/v1/bank';

export const BANK_PROVIDERS = ['mock', 'wise', 'enablebanking'] as const;
export type BankProvider = (typeof BANK_PROVIDERS)[number];
export type ConnectionStatus = 'pending' | 'active' | 'expired' | 'error';

export interface Institution {
  name: string;
  country: string;
}

export interface ConnectionInput {
  site_id: string;
  provider: BankProvider;
  name: string;
  token?: string;
  institution?: Institution;
}

export interface Connection {
  id: string;
  site_id: string;
  provider: string;
  name: string;
  institution?: Institution;
  status: ConnectionStatus;
  auth_url?: string;
  expires_at?: string;
  last_sync_at?: string;
  last_sync_error?: 'consent' | 'credentials' | 'unavailable';
  created_by: string;
  created_at: string;
  updated_at: string;
}

export interface BankAccount {
  id: string;
  site_id: string;
  connection_id: string;
  provider: string;
  name: string;
  iban_masked?: string;
  currency: string;
  balance?: { amount_cents: number; currency: string; type: string; at: string };
  status: 'active' | 'disconnected';
  last_sync_at?: string;
}

export interface BankTransaction {
  id: string;
  site_id: string;
  account_id: string;
  connection_id: string;
  booking_date: string;
  value_date?: string;
  amount_cents: number;
  currency: string;
  counterparty?: string;
  remittance?: string;
  category?: string;
}

export interface TransactionFilters {
  site?: string;
  account?: string;
  from?: string;
  to?: string;
  direction?: 'credit' | 'debit';
}

export const listConnections = (filters: { site?: string } & PageParams, signal?: Signal) =>
  listPage<Connection>(`${BASE}/connections`, filters, signal);

/** Creates a connection: active at once, or pending with an `auth_url` to open. */
export const createConnection = (input: ConnectionInput) =>
  http.post<Connection>(`${BASE}/connections`, input);

export const deleteConnection = (id: string) => http.delete(`${BASE}/connections/${enc(id)}`);

/** Completes the consent flow with the parameters the bank sent back. */
export const completeConnection = (
  id: string,
  params: { code?: string; state: string; error?: string },
) => request<Connection>(`${BASE}/connections/${enc(id)}/callback`, { query: params });

/** Starts a new consent (expiring, expired or rejected connection): returns the `auth_url` to open. */
export const reconnectConnection = (id: string) =>
  http.post<Connection>(`${BASE}/connections/${enc(id)}/reconnect`);

/** Imports the history of a connection since `from` (YYYY-MM-DD); transactions already known are skipped. */
export const backfillConnection = (id: string, from: string) =>
  http.post<{ accounts: number; imported: number }>(`${BASE}/connections/${enc(id)}/backfill`, {
    from,
  });

export const syncConnection = (id: string) =>
  http.post<{ accounts: number; imported: number }>(`${BASE}/connections/${enc(id)}/sync`);

export const listAccounts = (
  filters: { site?: string; connection?: string } & PageParams,
  signal?: Signal,
) => listPage<BankAccount>(`${BASE}/accounts`, filters, signal);

export const listTransactions = (filters: TransactionFilters & PageParams, signal?: Signal) =>
  listPage<BankTransaction>(`${BASE}/transactions`, filters, signal);

/** Connection ID encoded in a consent state (`<connection id>.<random>`). */
export function connectionIdFromState(state: string): string | undefined {
  const i = state.indexOf('.');
  return i > 0 ? state.slice(0, i) : undefined;
}
