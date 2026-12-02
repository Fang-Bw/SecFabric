import { defineConfig } from '@playwright/test'
import base from './playwright.config'

// The caller allocates a fresh loopback port; never reuse the user's instance.
const port = Number(process.env.SF_E2E_PORT)
const server = base.webServer
if (!server || Array.isArray(server)) throw new Error('Expected one isolated test server')
if (!Number.isInteger(port) || port < 1024 || port > 65535 || port === 8080) {
  throw new Error(
    'R8a requires SF_E2E_PORT to be an unused test port, excluding 8080',
  )
}
export default defineConfig({
  ...base,
  testDir: './e2e-r8a',
  outputDir: '../.cache/r8a/playwright',
  use: { ...base.use, viewport: { width: 1440, height: 1000 } },
  webServer: {
    ...server,
    env: { SF_E2E_PORT: String(port), SF_E2E_DEMO: '1' },
  },
})
