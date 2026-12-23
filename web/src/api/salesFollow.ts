import { enc, http, type Signal } from './client';
import type {
  Dashboard,
  OrderMargin,
  OrderTrace,
  PurchaseLink,
  PurchaseLinkInput,
  StockView,
} from './salesFollowTypes';

const BASE = '/v1/sales';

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
