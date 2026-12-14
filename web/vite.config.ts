import { defineConfig } from 'vitest/config'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'
export default defineConfig({
  plugins: [
    react(),
    tailwindcss(),
    {
      // Rollup 4.64.0 对 Closure Compiler 压缩产物的参数重赋值图（react-dom-client.production.js）
      // 执行 includeCallArgumentsWhenCalledAtPath 时会触发指数级路径回溯导致构建挂死。
      // 仅在 build 阶段外包空 try/finally，利用 tryCatchDeoptimization 跳过该预压缩文件的深层参数回溯，
      // 不影响运行时语义，同时保留 lucide-react 等其余模块完整 tree-shaking。
      name: 'react-dom-rollup464-treeshake-guard',
      apply: 'build',
      enforce: 'pre',
      transform(code, id) {
        if (!id.includes('?') && id.endsWith('react-dom-client.production.js')) {
          return { code: `try {\n${code}\n} finally {}\n`, map: null }
        }
      },
    },
  ],
  build: {
    rollupOptions: {
      output: {
        manualChunks(id) {
          if (!id.includes('node_modules')) return
          if (/react|scheduler/.test(id) && !id.includes('i18next'))
            return 'ui-vendor'
          if (/zod/.test(id)) return 'validation'
          if (/i18next/.test(id)) return 'i18n'
        },
      },
    },
  },
  server: {
    proxy: {
      '/api': 'http://127.0.0.1:8080',
      '/oapi': 'http://127.0.0.1:8080',
    },
  },
  test: {
    environment: 'jsdom',
    setupFiles: ['./src/test/setup.ts'],
    include: ['src/**/*.test.{ts,tsx}'],
    restoreMocks: true,
    testTimeout: 15000,
    maxWorkers: 3,
  },
})
