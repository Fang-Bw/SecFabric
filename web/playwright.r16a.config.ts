import { defineConfig } from '@playwright/test'
import base from './playwright.r13d.config'
export default defineConfig({
  ...base,
  testDir: './e2e-r16a',
  outputDir: '../.cache/r16a/playwright',
})
