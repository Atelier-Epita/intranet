import { pageQuery, request } from './client';
import type { Page, PageParams } from './types';

/** Bank-sync API (`services/bank-sync/openapi.yaml`). */
const BASE = '/v1/bank';
const enc = encodeURIComponent;
type Signal = AbortSignal | undefined;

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

function page<T>(path: string, query: object & PageParams, signal?: Signal) {
  const { limit, cursor, ...rest } = query as Record<string, string | undefined> & PageParams;
  return request<Page<T>>(`${BASE}${path}`, {
    query: { ...rest, ...pageQuery({ limit, cursor }) },
    signal,
  });
}

export function listConnections(filters: { site?: string } & PageParams, signal?: Signal) {
  return page<Connection>('/connections', filters, signal);
}

/** Creates a connection: active at once, or pending with an `auth_url` to open. */
export function createConnection(input: ConnectionInput): Promise<Connection> {
  return request(`${BASE}/connections`, { method: 'POST', body: input });
}

export function deleteConnection(id: string): Promise<void> {
  return request(`${BASE}/connections/${enc(id)}`, { method: 'DELETE' });
}

/** Completes the consent flow with the parameters the bank sent back. */
export function completeConnection(
  id: string,
  params: { code?: string; state: string; error?: string },
): Promise<Connection> {
  return request(`${BASE}/connections/${enc(id)}/callback`, { query: params });
}

/** Starts a new consent (expiring, expired or rejected connection): returns the `auth_url` to open. */
export function reconnectConnection(id: string): Promise<Connection> {
  return request(`${BASE}/connections/${enc(id)}/reconnect`, { method: 'POST' });
}

/** Imports the history of a connection since `from` (YYYY-MM-DD); transactions already known are skipped. */
export function backfillConnection(
  id: string,
  from: string,
): Promise<{ accounts: number; imported: number }> {
  return request(`${BASE}/connections/${enc(id)}/backfill`, { method: 'POST', body: { from } });
}

export function syncConnection(id: string): Promise<{ accounts: number; imported: number }> {
  return request(`${BASE}/connections/${enc(id)}/sync`, { method: 'POST' });
}

export function listAccounts(
  filters: { site?: string; connection?: string } & PageParams,
  signal?: Signal,
) {
  return page<BankAccount>('/accounts', filters, signal);
}

export function listTransactions(filters: TransactionFilters & PageParams, signal?: Signal) {
  return page<BankTransaction>('/transactions', filters, signal);
}

/** Connection ID encoded in a consent state (`<connection id>.<random>`). */
export function connectionIdFromState(state: string): string | undefined {
  const i = state.indexOf('.');
  return i > 0 ? state.slice(0, i) : undefined;
}
