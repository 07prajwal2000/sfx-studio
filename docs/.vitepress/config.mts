import { defineConfig } from 'vitepress'

const repo = 'https://github.com/07prajwal2000/sfx-studio'

export default defineConfig({
  title: 'sfx-studio',
  description: 'Make game sound effects and music from small JSON recipes, by hand or with an AI agent.',
  base: '/sfx-studio/',
  cleanUrls: true,
  head: [['link', { rel: 'icon', href: '/sfx-studio/favicon.ico' }]],
  themeConfig: {
    logo: '/logo.svg',
    search: { provider: 'local' },
    socialLinks: [{ icon: 'github', link: repo }],
    editLink: { pattern: repo + '/edit/main/docs/:path' },
    nav: [
      { text: 'Guide', link: '/getting-started' },
      { text: 'Commands', link: '/commands' },
      { text: 'Download', link: repo + '/releases' },
    ],
    sidebar: [
      { text: 'Guide', items: [
        { text: 'Getting started', link: '/getting-started' },
        { text: 'Sound effects', link: '/sound-effects' },
        { text: 'Music', link: '/music' },
        { text: 'SoundFonts', link: '/soundfonts' },
        { text: 'The editor', link: '/editor' },
        { text: 'For AI agents', link: '/agents' },
      ] },
      { text: 'Reference', items: [
        { text: 'Commands', link: '/commands' },
        { text: 'Recipe fields', link: '/fields' },
        { text: 'Licence', link: '/license' },
      ] },
    ],
  },
})
