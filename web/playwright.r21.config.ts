import { defineConfig } from '@playwright/test'
import base from './playwright.r13d.config'

export default defineConfig({
  ...base,
  testDir: './e2e-r21',
  outputDir: '../.cache/r21/playwright',
})
