import { request } from './client';
import type {
  Dashboard,
  Design,
  DesignInput,
  DesignScope,
  Failure,
  FailureInput,
  OrderMargin,
  OrderTrace,
  PurchaseLink,
  PurchaseLinkInput,
  StockView,
} from './salesProductionTypes';

const BASE = '/v1/sales';
const enc = encodeURIComponent;
type Signal = AbortSignal | undefined;

export function reportItemFailure(id: string, input: FailureInput): Promise<Failure> {
  return request(`${BASE}/items/${enc(id)}/failure`, { method: 'POST', body: input });
}

export async function listDesigns(order: string, signal?: Signal): Promise<Design[]> {
  const res = await request<{ items: Design[] }>(`${BASE}/orders/${enc(order)}/designs`, {
    signal,
  });
  return res.items;
}

export async function attachDesigns(order: string, input: DesignInput): Promise<Design[]> {
  const res = await request<{ items: Design[] }>(`${BASE}/orders/${enc(order)}/designs`, {
    method: 'POST',
    body: input,
  });
  return res.items;
}

export function rescopeDesign(
  id: string,
  patch: { scope: DesignScope; line_id?: string; item_ids?: string[] },
): Promise<Design> {
  return request(`${BASE}/designs/${enc(id)}`, { method: 'PATCH', body: patch });
}

export function deleteDesign(id: string): Promise<void> {
  return request(`${BASE}/designs/${enc(id)}`, { method: 'DELETE' });
}

export async function listPurchaseLinks(order: string, signal?: Signal): Promise<PurchaseLink[]> {
  const res = await request<{ items: PurchaseLink[] }>(`${BASE}/orders/${enc(order)}/purchases`, {
    signal,
  });
  return res.items;
}

export function linkPurchase(order: string, input: PurchaseLinkInput): Promise<PurchaseLink> {
  return request(`${BASE}/orders/${enc(order)}/purchases`, { method: 'POST', body: input });
}

export function refreshPurchaseLink(order: string, link: string): Promise<PurchaseLink> {
  return request(`${BASE}/orders/${enc(order)}/purchases/${enc(link)}/refresh`, { method: 'POST' });
}

export function unlinkPurchase(order: string, link: string): Promise<void> {
  return request(`${BASE}/orders/${enc(order)}/purchases/${enc(link)}`, { method: 'DELETE' });
}

export function getOrderTrace(order: string, signal?: Signal): Promise<OrderTrace> {
  return request(`${BASE}/orders/${enc(order)}/trace`, { signal });
}

export function getOrderMargin(order: string, signal?: Signal): Promise<OrderMargin> {
  return request(`${BASE}/orders/${enc(order)}/margin`, { signal });
}

export function getDashboard(site?: string, signal?: Signal): Promise<Dashboard> {
  return request(`${BASE}/dashboard${site ? `?site=${enc(site)}` : ''}`, { signal });
}

export function getOrderStock(order: string, signal?: Signal): Promise<StockView> {
  return request(`${BASE}/orders/${enc(order)}/stock`, { signal });
}

export function syncOrderStock(order: string): Promise<StockView> {
  return request(`${BASE}/orders/${enc(order)}/stock/sync`, { method: 'POST' });
}
