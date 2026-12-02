import { defineConfig, devices } from '@playwright/test'
import { execFileSync } from 'node:child_process'
import { mkdirSync, realpathSync } from 'node:fs'
import { resolve } from 'node:path'

const port = Number(process.env.SF_E2E_PORT ?? execFileSync(process.execPath, ['-e',
  "const s=require('node:net').createServer();s.listen(0,'127.0.0.1',()=>{const p=s.address().port;s.close(()=>process.stdout.write(String(p)))})",
], { encoding: 'utf8' }))
if (!Number.isInteger(port) || port < 1024 || port > 65535 || [8080, 8081, 8082, 8083].includes(port)) {
  throw new Error('R25b requires an unreserved random loopback port')
}
process.env.SF_E2E_PORT = String(port)
const root = resolve(import.meta.dirname, '..')
const localTemp = resolve(root, '.cache/r25b/tmp')
mkdirSync(localTemp, { recursive: true })
process.env.SF_E2E_BINARY = realpathSync(process.env.SF_E2E_BINARY || resolve(root, 'bin/secfabric'))

export default defineConfig({
  testDir: './e2e-r25b',
  outputDir: '../.cache/r25b/playwright',
  workers: 1, retries: 0, timeout: 600_000, reporter: 'list',
  expect: { timeout: 10_000 },
  use: {
    baseURL: `http://127.0.0.1:${port}`, trace: 'off', screenshot: 'only-on-failure',
    actionTimeout: 15_000, viewport: { width: 1440, height: 1000 },
  },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'], viewport: { width: 1440, height: 1000 } } }],
  webServer: {
    command: 'node e2e/server.mjs', url: `http://127.0.0.1:${port}/readyz`,
    reuseExistingServer: false, timeout: 120_000,
    gracefulShutdown: { signal: 'SIGTERM', timeout: 5_000 },
    env: {
      SF_E2E_PORT: String(port), SF_E2E_DEMO: '1', SF_E2E_DATA_SOURCES: '1', SF_E2E_VENDORS: '1',
      TMPDIR: process.env.TMPDIR || localTemp,
    },
  },
})
