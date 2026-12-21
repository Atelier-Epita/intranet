/** Services whose OpenAPI specification is rendered in the API reference. */
export interface ApiService {
  /** Output folder under docs/dev/api and sidebar key. */
  id: string;
  /** Sidebar label. */
  label: string;
  /** Path of the spec, relative to docs/site. */
  specPath: string;
}

/** Specs that do not exist yet (services in progress) are skipped automatically. */
export const apiServices: ApiService[] = [
  'gateway',
  'authz',
  'members',
  'audit',
  'files',
  'inventory',
  'events',
  'borrowing',
  'projects',
  'finance',
  'bank-sync',
  'notifications',
  'search',
  'devices',
  'sales',
  'discord',
  'shortlinks',
].map((id) => ({id, label: id, specPath: `../../services/${id}/openapi.yaml`}));
