import { defineConfig } from "@playwright/test";
import base from "./playwright.config";

const port = Number(process.env.SF_E2E_PORT);
if (!Number.isInteger(port) || port < 1024 || port > 65535 || [8080, 8081].includes(port)) {
  throw new Error("R12d requires a random SF_E2E_PORT excluding 8080/8081");
}
const server = base.webServer;
if (!server || Array.isArray(server)) throw new Error("Expected one isolated server");

export default defineConfig({
  ...base,
  testDir: "./e2e-r12d",
  projects: base.projects?.map((project) => ({ ...project, use: { ...project.use, viewport: { width: 1440, height: 1000 } } })),
  timeout: 600_000,
  outputDir: "../.cache/r12d/playwright",
  use: { ...base.use, actionTimeout: 15_000, viewport: { width: 1440, height: 1000 } },
  webServer: {
    ...server,
    timeout: 120_000,
    env: { SF_E2E_PORT: String(port), SF_E2E_DEMO: "1", SF_E2E_DATA_SOURCES: "1", SF_E2E_VENDORS: "1" },
  },
});
