import { pageQuery, request } from './client';
import type { Page, PageParams, PublicEvent, PublicEventDetail, PublicSettings } from './types';

export function getPublicSettings(signal?: AbortSignal): Promise<PublicSettings> {
  return request('/v1/public/settings', { signal });
}

export interface EventRange extends PageParams {
  from: string;
  to: string;
}

export function listPublicEvents(
  range: EventRange,
  signal?: AbortSignal,
): Promise<Page<PublicEvent>> {
  return request('/v1/public/events', {
    query: { from: range.from, to: range.to, ...pageQuery(range) },
    signal,
  });
}

/** One public event and its next occurrence (404 unless public). */
export function getPublicEvent(id: string, signal?: AbortSignal): Promise<PublicEventDetail> {
  return request(`/v1/public/events/${encodeURIComponent(id)}`, { signal });
}
