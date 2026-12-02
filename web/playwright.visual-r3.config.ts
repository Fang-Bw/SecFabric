import { defineConfig } from '@playwright/test'
import base from './playwright.r3.config'
export default defineConfig({
  ...base,
  testDir: './visual-r3',
  timeout: 300_000,
})
