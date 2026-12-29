import { defineConfig } from 'vitest/config'
import vue from '@vitejs/plugin-vue'
import Components from 'unplugin-vue-components/vite'
import { ElementPlusResolver } from 'unplugin-vue-components/resolvers'
export default defineConfig(({ mode, command }) => ({
  plugins: [
    mode === 'demo' && {
      name: 'local-demo',
      apply: 'serve',
      async configureServer(server) {
        const { demo } = await import('./demo')
        server.middlewares.use('/api/v1', demo)
      },
    },
    {
      name: 'element-dev-styles',
      apply: 'serve',
      transformIndexHtml() {
        return [
          {
            tag: 'link',
            attrs: {
              rel: 'stylesheet',
              href: '/node_modules/element-plus/dist/index.css',
            },
            injectTo: 'head-prepend',
          },
        ]
      },
    },
    vue(),
    Components({
      dts: 'src/components.d.ts',
      resolvers: [
        ElementPlusResolver({
          importStyle: command === 'serve' ? false : 'css',
        }),
      ],
    }),
  ],
  optimizeDeps: {
    include: [
      'element-plus/es',
      'element-plus',
      '@lucide/vue',
      'element-plus/es/locale/lang/zh-cn',
    ],
  },
  server:
    mode === 'demo'
      ? { host: '127.0.0.1', port: 5197, strictPort: true }
      : {
          proxy: {
            '/api/v1': process.env.API_PROXY_TARGET || 'http://127.0.0.1:8080',
          },
        },
  test: { environment: 'jsdom' },
}))
