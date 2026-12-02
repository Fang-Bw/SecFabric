import { defineConfig } from '@playwright/test'
import base from './playwright.config'
export default defineConfig({
  ...base,
  testDir: './e2e-r5',
  use: { ...base.use, actionTimeout: 15_000 },
  outputDir: '../.cache/r5/playwright',
  timeout: 240_000,
  webServer: {
    ...base.webServer,
    env: { SF_E2E_PORT: process.env.SF_E2E_PORT ?? '18765', SF_E2E_DEMO: '1' },
  },
})
