import { defineConfig } from '@playwright/test'
import base from './playwright.config'

const port = Number(process.env.SF_E2E_PORT)
if (!Number.isInteger(port) || port < 1024 || port > 65535 || [8080, 8081, 8082, 8083].includes(port)) {
  throw new Error('R20 requires an unreserved random SF_E2E_PORT')
}
export default defineConfig({
  ...base,
  testDir: './e2e-r20',
  outputDir: '../.cache/r20/playwright',
  timeout: 120_000,
  use: { ...base.use, viewport: { width: 1440, height: 1000 } },
})
