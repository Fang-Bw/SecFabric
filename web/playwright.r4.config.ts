import { defineConfig } from '@playwright/test'
import base from './playwright.config'

const port = Number(process.env.SF_E2E_PORT ?? 18767)
export default defineConfig({
  ...base,
  testDir: './e2e-r4',
  outputDir: '../.cache/r4/playwright',
  timeout: 120_000,
  use: { ...base.use, baseURL: `http://127.0.0.1:${port}` },
  webServer: {
    ...base.webServer,
    url: `http://127.0.0.1:${port}/readyz`,
    env: { SF_E2E_PORT: String(port) },
  },
})
