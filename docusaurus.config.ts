import {themes as prismThemes} from 'prism-react-renderer';
import type {Config} from '@docusaurus/types';
import type * as Preset from '@docusaurus/preset-classic';
import remarkStripHtmlComments from './src/remarkStripHtmlComments';
import sidebarItemsGenerator from './src/sidebarItemsGenerator';

const organizationName = 'nagulvali';
const projectName = 'golang-0-100';
const repoUrl = `https://github.com/${organizationName}/${projectName}`;

const config: Config = {
  title: 'Golang 0 → 100',
  tagline: 'Learn Go from your first program to production systems',
  favicon: 'img/logo.svg',

  // GitHub Pages serves the site at https://<organizationName>.github.io/<projectName>/
  url: `https://${organizationName}.github.io`,
  baseUrl: `/${projectName}/`,
  organizationName,
  projectName,
  trailingSlash: true,

  onBrokenLinks: 'throw',
  onBrokenAnchors: 'throw',

  future: {v4: true, faster: true},

  markdown: {
    // .md files are plain Markdown, so Go code such as <T> or {} in prose is
    // safe. Use the .mdx extension for a page that needs React components.
    format: 'detect',
    hooks: {onBrokenMarkdownLinks: 'throw'},
  },

  i18n: {defaultLocale: 'en', locales: ['en']},

  presets: [
    [
      'classic',
      {
        docs: {
          path: 'docs',
          routeBasePath: 'docs',
          sidebarPath: './sidebars.ts',
          sidebarItemsGenerator,
          beforeDefaultRemarkPlugins: [remarkStripHtmlComments],
        },
        blog: false,
        theme: {customCss: './src/css/custom.css'},
      } satisfies Preset.Options,
    ],
  ],

  themes: [
    [
      '@easyops-cn/docusaurus-search-local',
      {
        hashed: true,
        indexBlog: false,
        docsRouteBasePath: '/docs',
        highlightSearchTermsOnTargetPage: true,
        explicitSearchResultPath: true,
      },
    ],
  ],

  themeConfig: {
    colorMode: {
      defaultMode: 'dark',
      disableSwitch: false,
      respectPrefersColorScheme: false,
    },
    docs: {
      sidebar: {hideable: true, autoCollapseCategories: true},
    },
    tableOfContents: {minHeadingLevel: 2, maxHeadingLevel: 3},
    navbar: {
      title: 'Golang 0 → 100',
      logo: {alt: 'Golang 0 to 100', src: 'img/logo.svg'},
      items: [
        {
          type: 'docSidebar',
          sidebarId: 'courseSidebar',
          position: 'left',
          label: 'Course',
        },
        {
          href: repoUrl,
          position: 'right',
          className: 'navbar-github-link',
          'aria-label': 'GitHub repository',
        },
      ],
    },
    prism: {
      theme: prismThemes.oneLight,
      darkTheme: prismThemes.oneDark,
      additionalLanguages: [
        'bash', 'diff', 'json', 'toml', 'docker', 'makefile', 'lua', 'go-module',
      ],
    },
  } satisfies Preset.ThemeConfig,
};

export default config;
