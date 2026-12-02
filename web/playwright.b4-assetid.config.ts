import { defineConfig } from '@playwright/test';
import base from './playwright.config';
const port = Number(process.env.SF_E2E_PORT);
if (!Number.isInteger(port) || port < 1024 || port > 65535 || [8080,8081,8082,8083].includes(port)) {
  throw new Error('B4 requires a random SF_E2E_PORT outside 8080–8083');
}
export default defineConfig({
  ...base,
  testDir: './e2e-b4-assetid',
  outputDir: '../.cache/b4-assetid/playwright',
  timeout: 120_000,
  webServer: {...base.webServer, command: 'node e2e/server.mjs', url: `http://127.0.0.1:${port}/readyz`, reuseExistingServer: false, timeout: 60_000, env: {SF_E2E_PORT:String(port)}},
});
