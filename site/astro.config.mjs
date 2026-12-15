// @ts-check
import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';

// Placeholder until a domain is chosen. Set the SITE_URL repo variable to override.
const site = process.env.SITE_URL || 'https://leviathan.example';

export default defineConfig({
  site,
  integrations: [
    starlight({
      title: 'Leviathan',
      description: 'Self-hosted game servers for you and your crew.',
      logo: { src: './src/assets/mark.svg', replacesTitle: false },
      social: [{ icon: 'github', label: 'GitHub', href: 'https://github.com/ironsquishy/leviathan' }],
      expressiveCode: { themes: ['github-dark'], useStarlightDarkModeSwitch: false },
      customCss: [
        '@fontsource/saira-stencil-one/400.css',
        '@fontsource/rajdhani/600.css',
        '@fontsource/rajdhani/700.css',
        '@fontsource/inter/400.css',
        '@fontsource/inter/600.css',
        '@fontsource/jetbrains-mono/400.css',
        './src/styles/theme.css',
      ],
      sidebar: [
        { label: 'Start here', items: ['docs/quick-start', 'docs/requirements'] },
        { label: 'Install', items: ['docs/install', 'docs/update-uninstall', 'docs/install-script'] },
        { label: 'Go public', items: ['docs/domain-and-ports'] },
        { label: 'Running it', items: ['docs/roles', 'docs/game-templates'] },
      ],
    }),
  ],
});
