import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';
import { unified } from '@astrojs/markdown-remark';
import { deployment, deploymentHeaders } from './src/config/deployment';
import { defaultLocale, locales } from './src/i18n/locales';
import { messages } from './src/i18n/messages';

function navigation(key: 'start' | 'guides' | 'adapters' | 'reference') {
  return {
    label: messages[defaultLocale][key],
    translations: Object.fromEntries(
      Object.entries(messages).map(([locale, copy]) => [locale, copy[key]]),
    ),
  };
}

export default defineConfig({
  site: deployment.origin,
  output: 'static',
  trailingSlash: 'always',
  devToolbar: { enabled: false },
  markdown: {
    processor: unified(),
    shikiConfig: { theme: 'css-variables' },
  },
  integrations: [
    deploymentHeaders(),
    starlight({
      title: 'Chameleon',
      defaultLocale: 'root',
      locales: Object.fromEntries(
        Object.entries(locales).map(([lang, locale]) => [
          lang === defaultLocale ? 'root' : lang,
          { lang, label: locale.name },
        ]),
      ),
      description:
        'Manage your own portable agent harness. Rules, agents, MCP definitions and skills, with adapter-specific configuration you review before applying.',
      favicon: '/favicon.png',
      customCss: ['./src/styles/tokens.css', './src/styles/theme.css'],
      social: [
        {
          icon: 'github',
          label: 'GitHub',
          href: 'https://github.com/soulcodex/chameleon',
        },
      ],
      sidebar: [
        {
          ...navigation('start'),
          items: [
            { slug: 'index' },
            { slug: 'getting-started/installation' },
            { slug: 'getting-started/quickstart' },
            { slug: 'concepts/ownership' },
          ],
        },
        {
          ...navigation('guides'),
          items: [
            { slug: 'custom-rules' },
            { slug: 'agents' },
            { slug: 'guides/mcp' },
            { slug: 'skills' },
          ],
        },
        {
          ...navigation('adapters'),
          items: [{ slug: 'reference/adapters' }, { slug: 'guides/opencode' }],
        },
        {
          ...navigation('reference'),
          items: [
            { slug: 'commands' },
            { slug: 'reference/manifest' },
            { slug: 'reference/markdown' },
            { slug: 'reference/diagnostics' },
          ],
        },
        { slug: 'troubleshooting' },
      ],
      components: {
        SiteTitle: './src/components/SiteTitle.astro',
        MarkdownContent: './src/components/DocumentationContent.astro',
      },
      credits: false,
      lastUpdated: false,
      expressiveCode: false,
    }),
  ],
});
