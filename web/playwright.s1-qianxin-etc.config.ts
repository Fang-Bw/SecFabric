import { defineConfig, devices } from '@playwright/test'
import { execFileSync } from 'node:child_process'
import { fileURLToPath } from 'node:url'

process.env.SF_E2E_BINARY ??= fileURLToPath(new URL('../bin/secfabric', import.meta.url))

// Allocate on loopback without probing any fixed port; workers inherit this value.
if (!process.env.SF_E2E_PORT) {
  process.env.SF_E2E_PORT = execFileSync(process.execPath, ['-e',
    "const s=require('node:net').createServer();s.listen(0,'127.0.0.1',()=>{console.log(s.address().port);s.close()})",
  ], { encoding: 'utf8' }).trim()
}
const port = Number(process.env.SF_E2E_PORT)
if (!Number.isInteger(port) || port < 1024 || port > 65535 || [8080, 8081, 8082, 8083].includes(port)) {
  throw new Error('S1 requires an unreserved random loopback port')
}
export default defineConfig({
  testDir: './e2e-s1-qianxin-etc', outputDir: '../.cache/s1-qianxin-etc/playwright',
  fullyParallel: false, workers: 1, retries: 0, timeout: 180_000,
  expect: { timeout: 15_000 }, reporter: 'list',
  use: { baseURL: `http://127.0.0.1:${port}`, trace: 'off', screenshot: 'only-on-failure', viewport: { width: 1440, height: 1000 } },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }],
  webServer: {
    command: 'node e2e/server.mjs', url: `http://127.0.0.1:${port}/readyz`,
    reuseExistingServer: false, timeout: 60_000,
    gracefulShutdown: { signal: 'SIGTERM', timeout: 5_000 },
    env: { SF_E2E_PORT: String(port), SF_E2E_DEMO: '0' },
  },
})
