import { fileURLToPath, URL } from 'node:url'
import { readdirSync, readFileSync } from 'node:fs'
import { readdir, readFile, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { brotliCompressSync, constants as zlibConstants, gzipSync } from 'node:zlib'

import ui from '@nuxt/ui/vite'
import vue from '@vitejs/plugin-vue'
import { defineConfig } from 'vitest/config'

import { gameIconRegistry } from './src/components/activity/gameIcons.ts'
import { agreementIconRegistry } from './src/components/onboarding/agreementIcons.ts'

const uiIconRegistry = {
  arrowDown: 'i-ph-arrow-down', arrowLeft: 'i-ph-arrow-left',
  arrowRight: 'i-ph-arrow-right', arrowUp: 'i-ph-arrow-up',
  caution: 'i-ph-warning', check: 'i-ph-check',
  chevronDoubleLeft: 'i-ph-caret-double-left', chevronDoubleRight: 'i-ph-caret-double-right',
  chevronDown: 'i-ph-caret-down', chevronLeft: 'i-ph-caret-left',
  chevronRight: 'i-ph-caret-right', chevronUp: 'i-ph-caret-up',
  close: 'i-ph-x', copy: 'i-ph-copy', copyCheck: 'i-ph-check',
  dark: 'i-ph-moon', drag: 'i-ph-dots-six-vertical', ellipsis: 'i-ph-dots-three',
  error: 'i-ph-warning-circle', external: 'i-ph-arrow-square-out', eye: 'i-ph-eye',
  eyeOff: 'i-ph-eye-slash', file: 'i-ph-file', folder: 'i-ph-folder',
  folderOpen: 'i-ph-folder-open', hash: 'i-ph-hash', info: 'i-ph-info',
  light: 'i-ph-sun', loading: 'i-ph-spinner-gap', menu: 'i-ph-list',
  minus: 'i-ph-minus', panelClose: 'i-ph-sidebar-simple', panelOpen: 'i-ph-sidebar-simple',
  plus: 'i-ph-plus', reload: 'i-ph-arrows-clockwise', search: 'i-ph-magnifying-glass', mapPin: 'i-ph-map-pin',
  star: 'i-ph-star', stop: 'i-ph-stop', success: 'i-ph-check-circle',
  system: 'i-ph-monitor', tip: 'i-ph-lightbulb', upload: 'i-ph-upload-simple',
  warning: 'i-ph-warning-circle',
} as const

const explicitlyBundledIcons = [
  ...new Set([
    ...Object.values(uiIconRegistry),
    ...Object.values(gameIconRegistry),
    ...Object.values(agreementIconRegistry),
    'i-ph-infinity', 'i-ph-user', 'i-ph-user-plus', 'i-ph-users', 'i-ph-user-minus',
  ]),
]

function localeLeafKeys(value: unknown, prefix = ''): string[] {
  if (!value || typeof value !== 'object' || Array.isArray(value)) return prefix ? [prefix] : []
  return Object.entries(value).flatMap(([key, child]) => localeLeafKeys(child, prefix ? `${prefix}.${key}` : key))
}

function localeLeaves(value: unknown, prefix = '', output: Record<string, string> = {}): Record<string, string> {
  if (!value || typeof value !== 'object' || Array.isArray(value)) {
    if (typeof value === 'string') output[prefix] = value
    return output
  }
  for (const [key, child] of Object.entries(value)) localeLeaves(child, prefix ? `${prefix}.${key}` : key, output)
  return output
}

function validateLocaleParity(): void {
  const read = (name: string) => {
    const directory = new URL(`./locales/${name}/`, import.meta.url)
    return readdirSync(directory)
      .filter((file) => file.endsWith('.json'))
      .sort()
      .reduce<Record<string, unknown>>((messages, file) => ({
        ...messages,
        [file]: JSON.parse(readFileSync(new URL(file, directory), 'utf8')) as Record<string, unknown>,
      }), {})
  }
  const english = new Set(localeLeafKeys(read('en')))
  const englishLeaves = localeLeaves(read('en'))
  for (const name of ['zh-CN']) {
    const actual = new Set(localeLeafKeys(read(name)))
    const missing = [...english].filter((key) => !actual.has(key))
    const extra = [...actual].filter((key) => !english.has(key))
    if (missing.length || extra.length) throw new Error(`Locale ${name} does not match en.json. Missing: ${missing.join(', ')}. Extra: ${extra.join(', ')}`)
    const translatedLeaves = localeLeaves(read(name))
    for (const key of english) {
      const expected = [...englishLeaves[key].matchAll(/\{(\w+)\}/g)].map((match) => match[1]).sort().join(',')
      const actualPlaceholders = [...translatedLeaves[key].matchAll(/\{(\w+)\}/g)].map((match) => match[1]).sort().join(',')
      if (expected !== actualPlaceholders) throw new Error(`Locale ${name} placeholder mismatch at ${key}`)
    }
  }
}

async function precompressAssets(directory: string) {
  for (const name of await readdir(directory)) {
    if (!/\.(?:js|css)$/.test(name)) continue
    const path = join(directory, name)
    const source = await readFile(path)
    if (source.length < 1024) continue
    const brotli = brotliCompressSync(source, {
      params: { [zlibConstants.BROTLI_PARAM_QUALITY]: 9 },
    })
    if (brotli.length < source.length) await writeFile(path + '.br', brotli)
    const gzip = gzipSync(source, { level: 9 })
    if (gzip.length < source.length) await writeFile(path + '.gz', gzip)
  }
}

export default defineConfig({
  plugins: [
    vue(),
    ui({
      colorMode: false,
      ui: {
        colors: { primary: 'emerald', neutral: 'zinc' },
        icons: uiIconRegistry,
        button: {
          slots: {
            base: 'min-h-11 min-w-11 justify-center text-center',
            label: 'whitespace-normal text-wrap',
          },
          variants: {
            block: {
              true: {
                trailingIcon: 'ms-0',
              },
            },
          },
        },
        input: { slots: { base: 'min-h-11' } },
        inputNumber: { slots: { base: 'min-h-11 !px-12', increment: 'w-11 justify-center !pe-0', decrement: 'w-11 justify-center !ps-0' } },
        select: {
          slots: {
            base: 'min-h-11', item: 'min-h-11 items-center',
            content: 'tg-glass-menu', arrow: 'tg-glass-arrow',
          },
        },
        selectMenu: {
          slots: {
            base: 'min-h-11', item: 'min-h-11 items-center',
            content: 'tg-glass-menu', arrow: 'tg-glass-arrow',
          },
        },
        modal: {
          slots: {
            overlay: 'tg-modal-overlay tg-glass-backdrop', content: 'tg-modal tg-glass-modal tg-glass-surface',
            header: 'tg-overlay-header', wrapper: 'tg-overlay-copy', footer: 'tg-overlay-actions',
          },
          variants: {
            fullscreen: { true: { content: 'tg-modal--fullscreen' }, false: { content: 'tg-modal--windowed' } },
            scrollable: { true: { overlay: 'tg-modal-overlay--scrollable', content: 'tg-modal--scrollable' } },
          },
        },
        drawer: {
          slots: {
            overlay: 'tg-glass-backdrop', content: 'tg-drawer tg-glass-surface', container: 'tg-drawer__container',
            wrapper: 'tg-overlay-copy', footer: 'tg-overlay-actions tg-drawer__footer',
          },
        },
        slideover: {
          slots: {
            overlay: 'tg-glass-backdrop', content: 'tg-slideover tg-glass-surface', header: 'tg-overlay-header',
            wrapper: 'tg-overlay-copy', footer: 'tg-overlay-actions',
          },
        },
        tooltip: { slots: { content: 'tg-glass-tooltip', arrow: 'tg-glass-arrow' } },
        popover: { slots: { content: 'tg-glass-menu', arrow: 'tg-glass-arrow' } },
        dropdownMenu: { slots: { content: 'tg-glass-menu', arrow: 'tg-glass-arrow' } },
        contextMenu: { slots: { content: 'tg-glass-menu' } },
        navigationMenu: { slots: { viewport: 'tg-glass-menu', arrow: 'tg-glass-navigation-arrow' } },
        toast: { slots: { root: 'tg-glass-toast' } },
      },
      icon: {
        clientBundle: {
          icons: explicitlyBundledIcons,
          scan: {
            globInclude: ['**/*.{vue,ts}'],
          },
          sizeLimitKb: 512,
        },
      },
    }),
    {
      name: 'stub-unused-unovis-maplibre-worker',
      enforce: 'pre',
      resolveId(source, importer) {
        if (importer?.replace(/\\/g, '/').includes('/@unovis/ts/components/leaflet-map/') && source === './modules/map.js') {
          return '\0unused-unovis-leaflet-map'
        }
        if (source.endsWith('maplibre-worker-source.js') || source === 'maplibre-gl') {
          return '\0unused-unovis-maplibre'
        }
      },
      load(id) {
        if (id === '\0unused-unovis-leaflet-map') {
          return 'export const initialMapCenter = [36, 14]; export const initialMapZoom = 1.9; export async function setupMap() { return {} } export function updateTopoJson() {}'
        }
        if (id === '\0unused-unovis-maplibre') {
          return 'export default ""; export const version = "";'
        }
      },
    },
    {
      name: 'validate-locale-parity',
      buildStart: validateLocaleParity,
    },
    {
      name: 'precompress-release-assets',
      apply: 'build',
      writeBundle: async (options) => {
        if (options.dir) await precompressAssets(join(options.dir, 'assets'))
      },
    },
    {
      name: 'preserve-go-embed-placeholder',
      apply: 'build',
      closeBundle: () => writeFile(
        fileURLToPath(new URL('../internal/webui/dist/.placeholder', import.meta.url)),
        'Frontend assets are generated here by the Vite production build.\n',
      ),
    },
  ],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  optimizeDeps: {
    entries: ['index.html', 'admin.html', 'subscription.html'],
  },
  build: {
    rolldownOptions: {
      input: { main: fileURLToPath(new URL('./index.html', import.meta.url)), admin: fileURLToPath(new URL('./admin.html', import.meta.url)), subscription: fileURLToPath(new URL('./subscription.html', import.meta.url)) },
      output: {
        codeSplitting: {
          groups: [
            { name: 'vendor-vue', test: /node_modules[\\/](vue|@vue|vue-router|pinia)[\\/]/, priority: 20 },
            { name: 'vendor-charts', test: /node_modules[\\/](@unovis|d3-)[\\/]/, priority: 10 },
            { name: 'vendor-qr', test: /node_modules[\\/]qrcode[\\/]/, priority: 10 },
            { name: 'vendor-ui', test: /node_modules[\\/](@nuxt[\\/]ui|reka-ui)[\\/]/, priority: 10 },
          ],
        },
      },
    },
    target: 'es2020',
    outDir: '../internal/webui/dist',
    emptyOutDir: true,
    sourcemap: false,
    assetsDir: 'assets',
  },
  server: {
    proxy: {
      '/api': 'http://127.0.0.1:8080',
      '/healthz': 'http://127.0.0.1:8080',
      '/readyz': 'http://127.0.0.1:8080',
    },
  },
  test: {
    // Vitest 5 changed the default; retain the existing mock lifecycle.
    clearMocks: false,
    // Unovis Vue ships directory imports that require Vite resolution.
    server: { deps: { inline: ['@unovis/vue', '@unovis/ts'] } },
    environment: 'happy-dom',
    setupFiles: ['./src/test/storage-setup.ts', './src/test/setup.ts'],
    coverage: {
      provider: 'v8',
      reporter: ['text', 'html'],
      include: ['src/composables/**/*.ts', 'src/router/**/*.ts', 'src/stores/**/*.ts', 'src/utils/**/*.ts'],
    },
  },
})
