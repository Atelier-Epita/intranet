import { useQuery } from '@tanstack/react-query';
import { getSheet } from '../../api/borrowing';
import type { Sheet } from '../../api/borrowingTypes';
import type { Item } from '../../api/inventoryTypes';

/** Query keys of the borrowing module. */
export const borrowingKeys = {
  all: ['borrowing'] as const,
  lists: () => ['borrowing', 'list'] as const,
  sheet: (id: string) => ['borrowing', 'sheet', id] as const,
  persons: () => ['borrowing', 'persons'] as const,
  person: (id: string) => ['borrowing', 'person', id] as const,
};

/** URL overlays of the borrowing pages (`?modal=` / `?panel=`). */
export const BorrowingOverlays = {
  create: 'sheet-new',
  sheet: 'sheet',
  person: 'person',
  personCreate: 'person-new',
} as const;

/** URL of the sheet slide-out (also the borrowing context of drafts and returns). */
export function sheetHref(id: string): string {
  return `/app/borrowing?panel=${BorrowingOverlays.sheet}&id=${encodeURIComponent(id)}`;
}

/** URL of the creation stepper (borrowing context while it is open). */
export const CREATE_HREF = `/app/borrowing?modal=${BorrowingOverlays.create}`;

/** A sheet (detail cache shared by the slide-out sections). */
export function useSheet(id: string | undefined) {
  return useQuery({
    queryKey: borrowingKeys.sheet(id ?? ''),
    queryFn: ({ signal }) => getSheet(id ?? '', signal),
    enabled: Boolean(id),
  });
}

/** Item picked for a sheet (enough to display it and check its site). */
export interface PickedItem {
  id: string;
  name: string;
  short_code?: string;
  site_id?: string;
  status?: Item['status'];
}

export function pickedOf(item: Item): PickedItem {
  return {
    id: item.id,
    name: item.name,
    short_code: item.short_code,
    site_id: item.site_id,
    status: item.status,
  };
}

/** Default due date: in 7 days at 18:00 (local `datetime-local` value). */
export function defaultDue(now = new Date()): string {
  const d = new Date(now.getTime() + 7 * 86_400_000);
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T18:00`;
}

/** Converts a `datetime-local` value to an ISO instant (undefined when invalid). */
export function localToIso(value: string): string | undefined {
  const d = new Date(value);
  return Number.isNaN(d.getTime()) ? undefined : d.toISOString();
}

/** `datetime-local` value of an ISO instant in the browser time zone. */
export function isoToLocal(iso: string): string {
  const d = new Date(iso);
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

/** Lines of a sheet not returned yet. */
export function openLines(sheet: Sheet) {
  return sheet.lines.filter((l) => !l.returned_at);
}
