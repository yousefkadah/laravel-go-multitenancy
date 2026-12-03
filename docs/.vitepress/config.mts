import { defineConfig } from 'vitepress'

const notice = 'Community package — not affiliated with or endorsed by Laravel.'

export default defineConfig({
  title: 'Laravel Go Multitenancy',
  description: 'Automatic multi-tenancy for Laravel Go applications.',
  base: '/laravel-go-multitenancy/',
  lang: 'en-US',
  cleanUrls: true,
  lastUpdated: true,
  head: [
    ['link', { rel: 'icon', type: 'image/svg+xml', href: '/laravel-go-multitenancy/logo.svg' }],
    ['meta', { name: 'theme-color', content: '#00ADD8' }],
  ],
  themeConfig: {
    logo: '/logo.svg',
    siteTitle: 'Go Multitenancy',
    nav: [
      { text: 'Guide', link: '/guide/introduction' },
      { text: 'Reference', link: '/configuration' },
      { text: 'Changelog', link: '/roadmap' },
      { text: 'Laravel Rust version', link: 'https://yousefkadah.github.io/laravel-rust-multitenancy/' },
    ],
    sidebar: [
      {
        text: 'Getting started',
        items: [
          { text: 'Introduction', link: '/guide/introduction' },
          { text: 'Installation', link: '/guide/installation' },
          { text: 'Quickstart', link: '/guide/quickstart' },
        ],
      },
      {
        text: 'The basics',
        items: [
          { text: 'Tenants & domains', link: '/basics/tenants' },
          { text: 'Identification', link: '/basics/identification' },
          { text: 'Central vs tenant routes', link: '/basics/routes' },
        ],
      },
      {
        text: 'Automatic mode',
        items: [
          { text: "What's automatic", link: '/automatic/' },
          { text: 'Bootstrappers', link: '/automatic/bootstrappers' },
          { text: 'Queues & jobs', link: '/automatic/queues' },
        ],
      },
      {
        text: 'Database',
        items: [
          { text: 'Tenant databases', link: '/database/' },
          { text: 'Migrations & seeders', link: '/database/migrations' },
        ],
      },
      { text: 'Single-database tenancy', link: '/single-database' },
      { text: 'Lifecycle & events', link: '/lifecycle' },
      { text: 'Console commands', link: '/commands' },
      {
        text: 'Features',
        items: [
          { text: 'User impersonation', link: '/features/impersonation' },
          { text: 'Tenant config', link: '/features/tenant-config' },
          { text: 'Maintenance mode', link: '/features/maintenance' },
          { text: 'Pending tenants', link: '/features/pending-tenants' },
          { text: 'Tenant assets & URLs', link: '/features/assets' },
          { text: 'Universal routes', link: '/features/universal-routes' },
          { text: 'Resource syncing', link: '/features/syncing' },
        ],
      },
      { text: 'Testing', link: '/testing' },
      { text: 'Architecture & extending', link: '/architecture' },
      { text: 'Configuration reference', link: '/configuration' },
      { text: 'Comparison with stancl/tenancy', link: '/comparison' },
      { text: 'Roadmap & changelog', link: '/roadmap' },
    ],
    socialLinks: [{ icon: 'github', link: 'https://github.com/yousefkadah/laravel-go-multitenancy' }],
    editLink: {
      pattern: 'https://github.com/yousefkadah/laravel-go-multitenancy/edit/main/docs/:path',
      text: 'Edit this page on GitHub',
    },
    search: { provider: 'local' },
    outline: [2, 3],
    footer: {
      message: `${notice} Released under the MIT License.`,
      copyright: 'Copyright © 2026 Yousef Kadah',
    },
  },
})
