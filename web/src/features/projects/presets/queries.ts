import { useQuery } from '@tanstack/react-query';
import { listProjectPresets } from '../../../api/projects';

export const presetKeys = {
  all: ['projects', 'presets'] as const,
};

/** Every preset, by position (there are at most 100). */
export function usePresets(enabled = true) {
  return useQuery({
    queryKey: presetKeys.all,
    queryFn: async ({ signal }) => (await listProjectPresets({ limit: 100 }, signal)).items,
    enabled,
    staleTime: 60_000,
    retry: false,
  });
}
