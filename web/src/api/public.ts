import { enc, http, listPage, type Signal } from './client';
import type { PageParams, PublicEvent, PublicEventDetail, PublicSettings } from './types';

export const getPublicSettings = (signal?: Signal) =>
  http.get<PublicSettings>('/v1/public/settings', signal);

export interface EventRange extends PageParams {
  from: string;
  to: string;
}

export const listPublicEvents = (range: EventRange, signal?: Signal) =>
  listPage<PublicEvent>('/v1/public/events', range, signal);

/** One public event and its next occurrence (404 unless public). */
export const getPublicEvent = (id: string, signal?: Signal) =>
  http.get<PublicEventDetail>(`/v1/public/events/${enc(id)}`, signal);
