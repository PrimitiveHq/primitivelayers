import {themes as prismThemes} from 'prism-react-renderer';
import type {Config} from '@docusaurus/types';
import type * as Preset from '@docusaurus/preset-classic';

const config: Config = {
  title: 'PrimitiveLayers',
  tagline: 'Composable primitives for AI agents and design tools',
  favicon: 'img/favicon.svg',

  future: {
    v4: true,
  },

  url: 'https://primitivelayers.dev',
  baseUrl: '/',

  organizationName: 'primitivelayers',
  projectName: 'primitivelayers',

  onBrokenLinks: 'throw',

  i18n: {
    defaultLocale: 'en',
    locales: ['en'],
  },

  presets: [
    [
      'classic',
      {
        docs: {
          sidebarPath: './sidebars.ts',
          editUrl:
            'https://github.com/primitivelayers/primitivelayers/tree/main/website/',
        },
        blog: false,
        theme: {
          customCss: './src/css/custom.css',
        },
      } satisfies Preset.Options,
    ],
  ],

  markdown: {
    mermaid: true,
  },
  themes: [
    [
      require.resolve('@easyops-cn/docusaurus-search-local'),
      {
        hashed: true,
        indexBlog: false,
        docsRouteBasePath: '/docs',
      },
    ],
  ],

  themeConfig: {
    image: 'img/social-card.png',
    metadata: [
      {name: 'keywords', content: 'primitives, composable, AI agents, design tools, composition engine, discovery protocol'},
      {name: 'twitter:card', content: 'summary_large_image'},
    ],
    colorMode: {
      defaultMode: 'dark',
      respectPrefersColorScheme: true,
    },
    navbar: {
      title: 'PrimitiveLayers',
      logo: {
        alt: 'PrimitiveLayers Logo',
        src: 'img/logo.svg',
      },
      items: [
        {
          type: 'docSidebar',
          sidebarId: 'docsSidebar',
          position: 'left',
          label: 'Docs',
        },
        {
          to: '/docs/api-reference/discovery-protocol',
          label: 'API',
          position: 'left',
        },
        {
          to: '/docs/typescript-sdk/overview',
          label: 'SDK',
          position: 'left',
        },
        {
          href: 'https://github.com/primitivelayers/primitivelayers',
          position: 'right',
          className: 'header-github-link',
          'aria-label': 'GitHub repository',
        },
      ],
    },
    footer: {
      style: 'dark',
      links: [
        {
          title: 'Learn',
          items: [
            {label: 'Getting Started', to: '/docs/getting-started'},
            {label: 'Core Concepts', to: '/docs/core-concepts/primitives'},
            {label: 'Guides', to: '/docs/guides/building-a-dashboard'},
          ],
        },
        {
          title: 'Reference',
          items: [
            {label: 'API Reference', to: '/docs/api-reference/discovery-protocol'},
            {label: 'CLI Reference', to: '/docs/cli-reference'},
            {label: 'Configuration', to: '/docs/configuration'},
          ],
        },
        {
          title: 'Community',
          items: [
            {label: 'GitHub', href: 'https://github.com/primitivelayers/primitivelayers'},
            {label: 'Contributing', to: '/docs/contributing'},
            {label: 'Changelog', to: '/docs/changelog'},
          ],
        },
      ],
      copyright: `Copyright © ${new Date().getFullYear()} PrimitiveLayers Contributors. Built with Docusaurus.`,
    },
    prism: {
      theme: prismThemes.github,
      darkTheme: prismThemes.dracula,
      additionalLanguages: ['bash', 'json', 'go', 'typescript', 'docker'],
    },
  } satisfies Preset.ThemeConfig,
};

export default config;
