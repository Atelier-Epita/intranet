import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';

/** Modal names of the devices pages (`?modal=<name>`). */
export const DEVICE_MODALS = [
  'device-new',
  'device-edit',
  'device-moonraker',
  'device-log',
  'device-job',
  'device-attribution',
] as const;
export type DeviceModal = (typeof DEVICE_MODALS)[number];

/** Search parameters of the devices list (filters live in the page state). */
export interface DevicesSearch {
  /** Device slide-out with its `id` and active `tab`. */
  panel?: 'device';
  id?: string;
  tab?: string;
  modal?: DeviceModal;
  /** Target of a modal over the slide-out (e.g. the attributed print). */
  sub?: string;
}

/** Device slide-out: `?panel=device&id=<device>&tab=<tab>`. */
export function useDevicePanel() {
  return useRouteOverlay('device', { param: 'panel', keys: ['tab'] });
}

/**
 * Modal over the device slide-out: `?modal=<name>&sub=<target>`. It uses `sub` so that closing
 * it keeps the `id` of the slide-out.
 */
export function useDeviceModal(name: Exclude<DeviceModal, 'device-new'>) {
  return useRouteOverlay(name, { idKey: 'sub' });
}

/** Parses the search parameters of the devices route. */
export function parseDevicesSearch(search: Record<string, unknown>): DevicesSearch {
  const str = (v: unknown) => (typeof v === 'string' && v ? v : undefined);
  return {
    panel: search.panel === 'device' ? 'device' : undefined,
    id: str(search.id),
    tab: str(search.tab),
    modal: DEVICE_MODALS.find((m) => m === search.modal),
    sub: str(search.sub),
  };
}
