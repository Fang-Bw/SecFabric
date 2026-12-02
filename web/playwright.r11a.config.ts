import { defineConfig } from "@playwright/test";
import base from "./playwright.config";

const port = Number(process.env.SF_E2E_PORT);
if (
  !Number.isInteger(port) ||
  port < 1024 ||
  port > 65535 ||
  [8080, 8081].includes(port)
)
  throw new Error("R11a requires a fresh SF_E2E_PORT excluding 8080 and 8081");
const server = base.webServer;
if (!server || Array.isArray(server))
  throw new Error("Expected one isolated test server");
export default defineConfig({
  ...base,
  testDir: "./e2e-r11a",
  projects: base.projects?.map((project) => ({
    ...project,
    use: { ...project.use, viewport: { width: 1440, height: 1000 } },
  })),
  outputDir: "../.cache/r11a/playwright",
  timeout: 240_000,
  use: {
    ...base.use,
    actionTimeout: 10000,
    viewport: { width: 1440, height: 1000 },
  },
  webServer: {
    ...server,
    env: { SF_E2E_PORT: String(port), SF_E2E_DEMO: "1" },
  },
});
