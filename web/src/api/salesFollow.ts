import { enc, http, type Signal } from './client';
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

export const reportItemFailure = (id: string, input: FailureInput) =>
  http.post<Failure>(`${BASE}/items/${enc(id)}/failure`, input);

export const listDesigns = (order: string, signal?: Signal) =>
  http
    .get<{ items: Design[] }>(`${BASE}/orders/${enc(order)}/designs`, signal)
    .then((r) => r.items);

export const attachDesigns = (order: string, input: DesignInput) =>
  http
    .post<{ items: Design[] }>(`${BASE}/orders/${enc(order)}/designs`, input)
    .then((r) => r.items);

export const rescopeDesign = (
  id: string,
  patch: { scope: DesignScope; line_id?: string; item_ids?: string[] },
) => http.patch<Design>(`${BASE}/designs/${enc(id)}`, patch);

export const deleteDesign = (id: string) => http.delete(`${BASE}/designs/${enc(id)}`);

export const listPurchaseLinks = (order: string, signal?: Signal) =>
  http
    .get<{ items: PurchaseLink[] }>(`${BASE}/orders/${enc(order)}/purchases`, signal)
    .then((r) => r.items);

export const linkPurchase = (order: string, input: PurchaseLinkInput) =>
  http.post<PurchaseLink>(`${BASE}/orders/${enc(order)}/purchases`, input);

export const refreshPurchaseLink = (order: string, link: string) =>
  http.post<PurchaseLink>(`${BASE}/orders/${enc(order)}/purchases/${enc(link)}/refresh`);

export const unlinkPurchase = (order: string, link: string) =>
  http.delete(`${BASE}/orders/${enc(order)}/purchases/${enc(link)}`);

export const getOrderTrace = (order: string, signal?: Signal) =>
  http.get<OrderTrace>(`${BASE}/orders/${enc(order)}/trace`, signal);

export const getOrderMargin = (order: string, signal?: Signal) =>
  http.get<OrderMargin>(`${BASE}/orders/${enc(order)}/margin`, signal);

export const getDashboard = (signal?: Signal) => http.get<Dashboard>(`${BASE}/dashboard`, signal);

export const getOrderStock = (order: string, signal?: Signal) =>
  http.get<StockView>(`${BASE}/orders/${enc(order)}/stock`, signal);

export const syncOrderStock = (order: string) =>
  http.post<StockView>(`${BASE}/orders/${enc(order)}/stock/sync`);
