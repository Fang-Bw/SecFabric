import { defineConfig, devices } from '@playwright/test'

const port = Number(process.env.SF_E2E_PORT)
if (!Number.isInteger(port) || port < 1024 || port > 65535 || [8080, 8081, 8082, 8083].includes(port)) {
  throw new Error('B3-detect requires a random SF_E2E_PORT excluding 8080–8083')
}
if (!process.env.SF_E2E_BINARY) throw new Error('B3-detect requires a freshly built SF_E2E_BINARY')

export default defineConfig({
  testDir: './e2e-b3-detect',
  outputDir: '../.cache/b3-detect/playwright',
  fullyParallel: false,
  workers: 1,
  retries: 0,
  timeout: 600_000,
  expect: { timeout: 15_000 },
  reporter: 'list',
  use: {
    baseURL: `http://127.0.0.1:${port}`,
    viewport: { width: 1440, height: 1000 },
    actionTimeout: 15_000,
    trace: 'off',
    screenshot: 'only-on-failure',
  },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'], viewport: { width: 1440, height: 1000 } } }],
  webServer: {
    command: 'node e2e/server.mjs',
    url: `http://127.0.0.1:${port}/readyz`,
    reuseExistingServer: false,
    timeout: 60_000,
    gracefulShutdown: { signal: 'SIGTERM', timeout: 5_000 },
    env: { SF_E2E_PORT: String(port), SF_E2E_DEMO: '0' },
  },
})
