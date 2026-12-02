import { defineConfig } from '@playwright/test'
import { execFileSync } from 'node:child_process'
import base from './playwright.config'

// Allocate a fresh listener without probing any existing service. This config
// also runs directly after merging, without a batch wrapper or custom TMPDIR.
const allocate = `
const net = require('node:net');
const server = net.createServer();
server.listen(0, '127.0.0.1', () => {
  const port = server.address().port;
  server.close(() => { process.stdout.write(String(port)); });
});
`
const port = Number(process.env.SF_E2E_PORT || execFileSync(process.execPath, ['-e', allocate], { encoding: 'utf8' }))
if (!Number.isInteger(port) || port < 1024 || port > 65535 || [8080, 8081, 8082, 8083].includes(port)) {
  throw new Error('C1 requires an unreserved random loopback port')
}
// Playwright loads the config again in workers; reuse this run's allocation.
process.env.SF_E2E_PORT = String(port)
const server = base.webServer
if (!server || Array.isArray(server)) throw new Error('Expected one isolated server')
export default defineConfig({
  ...base,
  testDir: './e2e-c1-threatbook',
  outputDir: '../.cache/c1-threatbook/playwright',
  timeout: 180_000,
  use: { ...base.use, baseURL: `http://127.0.0.1:${port}`, viewport: { width: 1440, height: 1000 } },
  webServer: {
    ...server,
    url: `http://127.0.0.1:${port}/readyz`,
    timeout: 120_000,
    env: { SF_E2E_PORT: String(port), SF_E2E_DEMO: '0' },
  },
})
