import { defineConfig } from "@playwright/test";
import base from "./playwright.config";
const port = Number(process.env.SF_E2E_PORT);
if (!Number.isInteger(port) || port < 1024 || port > 65535 || port === 8080)
  throw new Error(
    "R10 requires an isolated random SF_E2E_PORT, excluding 8080",
  );
const server = base.webServer;
if (!server || Array.isArray(server))
  throw new Error("Expected one isolated server");
export default defineConfig({
  ...base,
  testDir: "./e2e-r10",
  outputDir: "../.cache/r10c/playwright",
  timeout: 180000,
  projects: base.projects?.map((project) => ({
    ...project,
    use: { ...project.use, viewport: { width: 1440, height: 900 } },
  })),
  use: { ...base.use, viewport: { width: 1440, height: 900 } },
  webServer: {
    ...server,
    env: {
      SF_E2E_PORT: String(port),
      SF_E2E_DEMO: "1",
      SF_E2E_DATA_SOURCES: "1",
    },
  },
});
