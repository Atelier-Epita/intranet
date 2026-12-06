import {existsSync} from 'node:fs';
import type * as Preset from '@docusaurus/preset-classic';
import type {Config} from '@docusaurus/types';
import type {APIOptions, PluginOptions} from 'docusaurus-plugin-openapi-docs/src/types';
import {themes as prismThemes} from 'prism-react-renderer';
import {createSafeApiPageMD} from './api-markdown';
import {apiServices} from './api-services';

/** Public URL of the documentation (env `DOCS_URL`). */
const url = process.env.DOCS_URL ?? 'https://docs.atelier-maker.fr';

/** One OpenAPI plugin entry per service whose openapi.yaml exists in the repository. */
const openapi: PluginOptions = {
  id: 'api',
  docsPluginId: 'classic',
  config: Object.fromEntries(
    apiServices
      .filter((s) => existsSync(s.specPath))
      .map((s) => [
        s.id,
        {
          specPath: s.specPath,
          outputDir: `docs/dev/api/${s.id}`,
          showSchemas: false,
          markdownGenerators: {createApiPageMD: createSafeApiPageMD},
          sidebarOptions: {groupPathsBy: 'tag'},
        } satisfies APIOptions,
      ]),
  ),
};

const config: Config = {
  title: 'Atelier Intranet',
  tagline: "Documentation de l'intranet de L'Atelier, makerspace de l'EPITA",
  favicon: 'img/logo-yellow.svg',
  url,
  baseUrl: '/',
  trailingSlash: false,
  onBrokenLinks: 'throw',
  onBrokenAnchors: 'throw',

  i18n: {
    defaultLocale: 'fr',
    locales: ['fr', 'en'],
    localeConfigs: {
      fr: {label: 'Français', htmlLang: 'fr-FR'},
      en: {label: 'English', htmlLang: 'en-GB'},
    },
  },

  markdown: {
    mermaid: true,
    hooks: {onBrokenMarkdownLinks: 'throw', onBrokenMarkdownImages: 'throw'},
  },

  presets: [
    [
      'classic',
      {
        docs: {
          routeBasePath: '/',
          sidebarPath: './sidebars.ts',
          docItemComponent: '@theme/ApiItem',
          showLastUpdateTime: false,
        },
        blog: false,
        theme: {customCss: './src/css/custom.css'},
      } satisfies Preset.Options,
    ],
  ],

  plugins: [['docusaurus-plugin-openapi-docs', openapi as unknown as Record<string, unknown>]],
  themes: [
    '@docusaurus/theme-mermaid',
    'docusaurus-theme-openapi-docs',
    [
      '@easyops-cn/docusaurus-search-local',
      {hashed: true, language: ['fr', 'en'], docsRouteBasePath: '/', indexBlog: false},
    ],
  ],

  themeConfig: {
    image: 'img/logo-yellow.svg',
    colorMode: {defaultMode: 'light', respectPrefersColorScheme: true},
    docs: {sidebar: {hideable: true}},
    navbar: {
      title: 'Atelier Intranet',
      logo: {alt: "Logo de L'Atelier", src: 'img/logo-blue.svg', srcDark: 'img/logo-yellow.svg'},
      items: [
        {type: 'docSidebar', sidebarId: 'guide', position: 'left', label: 'Guide utilisateur'},
        {type: 'docSidebar', sidebarId: 'dev', position: 'left', label: 'Développeurs'},
        {to: '/dev/api', position: 'left', label: 'API'},
        {type: 'localeDropdown', position: 'right'},
      ],
    },
    footer: {
      style: 'dark',
      links: [
        {
          title: 'Guide utilisateur',
          items: [
            {label: 'Démarrage rapide', to: '/guide/demarrage-rapide'},
            {label: 'Glossaire', to: '/guide/glossaire'},
          ],
        },
        {
          title: 'Développeurs',
          items: [
            {label: 'Démarrage rapide', to: '/dev/quick-start'},
            {label: 'Architecture', to: '/dev/architecture'},
            {label: 'Contribuer', to: '/dev/contributing'},
          ],
        },
      ],
      copyright: "L'Atelier, association étudiante de l'EPITA.",
    },
    mermaid: {theme: {light: 'neutral', dark: 'dark'}},
    prism: {
      theme: prismThemes.github,
      darkTheme: prismThemes.dracula,
      additionalLanguages: ['bash', 'go', 'protobuf', 'yaml', 'json', 'csv', 'python'],
    },
  } satisfies Preset.ThemeConfig,
};

export default config;
