import { defineConfig } from '@playwright/test';
import base from './playwright.config';

const port = Number(process.env.SF_E2E_PORT);
if (!Number.isInteger(port) || port < 1024 || port > 65535 || [8080, 8081, 8082, 8083].includes(port)) {
  throw new Error('R22a requires a random SF_E2E_PORT excluding 8080–8083');
}
const server = base.webServer;
if (!server || Array.isArray(server)) throw new Error('Expected one isolated server');

export default defineConfig({
  ...base,
  testDir: './e2e-r22a',
  timeout: 180_000,
  outputDir: '../.cache/r22a/playwright',
  use: { ...base.use, viewport: { width: 1440, height: 1000 } },
  webServer: {
    ...server,
    timeout: 120_000,
    env: { SF_E2E_PORT: String(port), SF_E2E_DEMO: '0' },
  },
});
