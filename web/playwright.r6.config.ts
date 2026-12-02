import { defineConfig } from '@playwright/test'
import base from './playwright.config'

export default defineConfig({
  ...base,
  testDir: './e2e-r6',
  outputDir: '../.cache/r6/playwright',
  timeout: 240_000,
  use: { ...base.use, permissions: ['clipboard-read', 'clipboard-write'] },
  webServer: {
    ...base.webServer,
    env: { SF_E2E_PORT: process.env.SF_E2E_PORT ?? '18765', SF_E2E_DEMO: '1' },
  },
})
