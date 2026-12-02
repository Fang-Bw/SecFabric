import { defineConfig, devices } from '@playwright/test'
import { createServer } from 'node:net'

async function portForRun() {
  if (process.env.SF_E2E_PORT) {
    const port = Number(process.env.SF_E2E_PORT)
    if (!Number.isInteger(port) || port < 1024 || port > 65535 || [8080, 8081, 8082, 8083].includes(port)) {
      throw new Error('R25a requires an unreserved port')
    }
    return port
  }
  const server = createServer()
  await new Promise<void>((resolve, reject) => { server.once('error', reject); server.listen(0, '127.0.0.1', resolve) })
  const address = server.address()
  await new Promise<void>((resolve, reject) => server.close(error => error ? reject(error) : resolve()))
  if (!address || typeof address === 'string') throw new Error('Random port unavailable')
  if ([8080, 8081, 8082, 8083].includes(address.port)) return portForRun()
  return address.port
}

const port = await portForRun()
export default defineConfig({
  testDir: './e2e-r25a', outputDir: '../.cache/r25a/playwright',
  fullyParallel: false, workers: 1, retries: 0, timeout: 120_000,
  expect: { timeout: 10_000 }, reporter: 'list',
  use: { baseURL: `http://127.0.0.1:${port}`, viewport: { width: 1440, height: 1000 }, trace: 'off', screenshot: 'only-on-failure' },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'], viewport: { width: 1440, height: 1000 } } }],
  webServer: {
    command: 'node e2e/server.mjs', url: `http://127.0.0.1:${port}/readyz`,
    reuseExistingServer: false, timeout: 120_000,
    gracefulShutdown: { signal: 'SIGTERM', timeout: 5_000 },
    env: { SF_E2E_PORT: String(port), SF_E2E_DEMO: '1', SF_E2E_DATA_SOURCES: '1', SF_E2E_VENDORS: '1' },
  },
})
