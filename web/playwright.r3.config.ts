import { defineConfig } from '@playwright/test'
import base from './playwright.config'
export default defineConfig({
  ...base,
  testDir: './e2e-r3',
  outputDir: '../.cache/r3/playwright',
  webServer: {
    ...base.webServer,
    env: { SF_E2E_PORT: process.env.SF_E2E_PORT ?? '18765', SF_E2E_DEMO: '1' },
  },
})
