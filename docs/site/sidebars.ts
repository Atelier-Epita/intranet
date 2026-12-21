import {existsSync} from 'node:fs';
import {createRequire} from 'node:module';
import type {SidebarsConfig} from '@docusaurus/plugin-content-docs';
import {apiServices} from './api-services';

type Items = any[];

const require = createRequire(import.meta.url);

/** Generated OpenAPI sidebars (`pnpm gen-api`), one category per service with a spec. */
function apiCategories(): Items {
  return apiServices
    .filter((s) => existsSync(`./docs/dev/api/${s.id}/sidebar.ts`))
    .map((s) => ({
      type: 'category' as const,
      label: s.label,
      link: {type: 'generated-index' as const, slug: `/dev/api/${s.id}`},
      key: `api-${s.id}`,
      items: withKeys(require(`./docs/dev/api/${s.id}/sidebar.ts`).default, `api-${s.id}`),
    }));
}

/**
 * Gives generated categories a translation key unique across services: tag categories such as
 * `UNTAGGED` or `events` appear in several specs and would otherwise collide in the i18n files.
 */
function withKeys(items: any[], prefix: string): any[] {
  return items.map((item) =>
    item?.type === 'category'
      ? {...item, key: `${prefix}-${item.label}`, items: withKeys(item.items ?? [], `${prefix}-${item.label}`)}
      : item,
  );
}

const sidebars: SidebarsConfig = {
  guide: [
    'guide/index',
    'guide/demarrage-rapide',
    'guide/recherche',
    'guide/organisation',
    {
      type: 'category',
      label: 'Membres',
      link: {type: 'doc', id: 'guide/membres/index'},
      items: ['guide/membres/taches', 'guide/membres/details'],
    },
    {
      type: 'category',
      label: 'Mon profil',
      link: {type: 'doc', id: 'guide/profil/index'},
      items: [
        'guide/profil/notifications',
        'guide/profil/cles-api',
        'guide/profil/assistants-ia',
        'guide/profil/donnees-personnelles',
      ],
    },
    {
      type: 'category',
      label: 'Rôles et permissions',
      link: {type: 'doc', id: 'guide/roles/index'},
      items: ['guide/roles/taches', 'guide/roles/arn', 'guide/roles/mode-admin', 'guide/roles/details'],
    },
    'guide/administration',
    'guide/audit',
    'guide/projets',
    'guide/finances',
    'guide/ventes',
    'guide/machines',
    {
      type: 'category',
      label: 'Bientôt disponible',
      items: [
        'guide/bientot/inventaire',
        'guide/bientot/emprunts',
        'guide/bientot/evenements',
      ],
    },
    'guide/import-csv',
    'guide/liens-entre-modules',
    'guide/glossaire',
  ],
  dev: [
    'dev/index',
    'dev/quick-start',
    'dev/technologies',
    'dev/project-structure',
    {
      type: 'category',
      label: 'Architecture',
      link: {type: 'doc', id: 'dev/architecture/index'},
      items: [
        'dev/architecture/communication',
        'dev/architecture/cqrs',
        'dev/architecture/kafka',
        'dev/architecture/identity',
        'dev/architecture/authorization',
        'dev/architecture/encryption',
        'dev/architecture/observability',
        'dev/architecture/flows',
      ],
    },
    {
      type: 'category',
      label: 'Services',
      link: {type: 'doc', id: 'dev/services/index'},
      items: [
        'dev/services/gateway',
        'dev/services/authz',
        'dev/services/members',
        'dev/services/audit',
        'dev/services/vision',
        'dev/services/files',
        'dev/services/inventory',
        'dev/services/events',
        'dev/services/borrowing',
        'dev/services/projects',
        'dev/services/sales',
        'dev/services/finance',
        'dev/services/bank-sync',
        'dev/services/notifications',
        'dev/services/search',
        'dev/services/devices',
        'dev/services/mcp',
        'dev/services/signatures',
        'dev/services/discord',
        'dev/services/shortlinks',
      ],
    },
    'dev/libraries',
    {
      type: 'category',
      label: 'API reference',
      link: {type: 'doc', id: 'dev/api/index'},
      items: ['dev/api/access-levels', 'dev/api/rpc-authz', 'dev/api/vision', ...apiCategories()],
    },
    'dev/csv-formats',
    'dev/contributing',
  ],
};

export default sidebars;
