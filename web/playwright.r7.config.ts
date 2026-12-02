import { defineConfig } from "@playwright/test";
import base from "./playwright.config";
export default defineConfig({
  ...base,
  testDir: "./e2e-r7",
  timeout: 240_000,
  outputDir: "../.cache/r7/playwright",
  use: { ...base.use, actionTimeout: 15000, viewport: { width: 1440, height: 1000 } },
  webServer: {
    ...base.webServer,
    env: { SF_E2E_PORT: process.env.SF_E2E_PORT ?? "18765", SF_E2E_DEMO: "1" },
  },
});
