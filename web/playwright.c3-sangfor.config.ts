import { defineConfig, devices } from '@playwright/test'
import { execFileSync } from 'node:child_process'
import { mkdirSync, realpathSync } from 'node:fs'
import { resolve } from 'node:path'

// Allocate, never probe, a loopback port. Worker imports reuse the chosen value.
const port = Number(process.env.SF_E2E_PORT ?? execFileSync(process.execPath, ['-e',
  "const s=require('node:net').createServer();s.listen(0,'127.0.0.1',()=>{const p=s.address().port;s.close(()=>process.stdout.write(String(p)))})",
], { encoding: 'utf8' }))
if (!Number.isInteger(port) || port < 1024 || port > 65535 || [8080, 8081, 8082, 8083].includes(port)) {
  throw new Error('C3 requires an unreserved random loopback port')
}
process.env.SF_E2E_PORT = String(port)
const projectRoot = resolve(import.meta.dirname, '..')
const localTemp = resolve(projectRoot, '.cache/c3-sangfor/tmp')
mkdirSync(localTemp, { recursive: true })
// Direct invocation needs only the standard freshly built binary, no wrapper.
process.env.SF_E2E_BINARY = realpathSync(process.env.SF_E2E_BINARY || resolve(projectRoot, 'bin/secfabric'))
export default defineConfig({
  testDir: './e2e-c3-sangfor', outputDir: '../.cache/c3-sangfor/playwright',
  workers: 1, retries: 0, timeout: 300_000, reporter: 'list',
  expect: { timeout: 15_000 },
  use: { baseURL: `http://127.0.0.1:${port}`, trace: 'off', screenshot: 'only-on-failure' },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }],
  webServer: {
    command: 'node e2e/server.mjs', url: `http://127.0.0.1:${port}/readyz`,
    reuseExistingServer: false, timeout: 60_000,
    gracefulShutdown: { signal: 'SIGTERM', timeout: 5_000 },
    env: { SF_E2E_PORT: String(port), SF_E2E_DEMO: '0', TMPDIR: process.env.TMPDIR || localTemp },
  },
})
