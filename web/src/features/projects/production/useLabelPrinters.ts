import { useQuery } from '@tanstack/react-query';
import { listDevices } from '../../../api/devices';

/** Label printers of a site. */
export function useLabelPrinters(site: string, enabled: boolean) {
  return useQuery({
    queryKey: ['devices', 'label-printers', site],
    queryFn: async ({ signal }) =>
      (await listDevices({ site, kind: 'label_printer', limit: 50 }, signal)).items,
    enabled,
    staleTime: 60_000,
  });
}
