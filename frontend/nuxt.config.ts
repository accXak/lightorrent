import tailwindcss from '@tailwindcss/vite';
import { fileURLToPath } from 'node:url'
// https://nuxt.com/docs/api/configuration/nuxt-config
export default defineNuxtConfig({
  ssr: false,

  modules: ['@nuxt/icon/module', '@pinia/nuxt', 'sigma-ui-nuxt', '@nuxtjs/i18n', 'nuxt-qrcode'],
  compatibilityDate: '2025-07-15',
  devtools: { enabled: true },

  icon: {
    provider: 'server',
    clientBundle: {
      scan: true,
    },
    serverBundle: {
      collections: ['mdi']
    }
  },

  i18n: {
    langDir: 'locales',
    defaultLocale: 'en',
    locales: [
      { code: 'en', language: 'en-US', file: { path: 'en.ts', cache: false } },
      { code: 'ru', language: 'ru-RU', file: { path: 'ru.ts', cache: false } },
    ],
    strategy: 'no_prefix',
    vueI18n: './i18n.config.ts',
  },

  devServer: {
    host: '127.0.0.1',
    // port: 9245
  },

  nitro: {
    output: {
      publicDir: fileURLToPath(new URL('./dist', import.meta.url))
    }
  },

  vite: {
    plugins: [tailwindcss()]
  },

  css: [
    '~/assets/css/tailwind.css',
    '~/assets/css/animations.css',
  ]
})