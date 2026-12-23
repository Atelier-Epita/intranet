import type { ProjectPreset } from '../api/projectTypes';

/** The default preset of ordinary projects. */
export function preset(o: Partial<ProjectPreset> = {}): ProjectPreset {
  return {
    id: 'S1',
    version: 4,
    name: 'Projet simple',
    description: 'Pour commencer sans rien préparer.',
    purpose: 'general',
    modules: ['needs', 'files'],
    default_module: '',
    tags: [],
    needs: [],
    is_default: true,
    position: 0,
    created_at: '2026-12-01T10:00:00Z',
    updated_at: '2026-12-01T10:00:00Z',
    ...o,
  };
}
