import { defineConfig } from "@playwright/test";
import base from "./playwright.config";

const port = Number(process.env.SF_E2E_PORT);
if (!Number.isInteger(port) || port < 1024 || port > 65535 || [8080, 8081, 8082, 8083].includes(port)) {
  throw new Error("R13g requires a random SF_E2E_PORT excluding 8080–8083");
}
export default defineConfig({
  ...base,
  testDir: "./e2e-r13g",
  outputDir: "../.cache/r13g/catalog-playwright",
  use: { ...base.use, viewport: { width: 1440, height: 1000 } },
});
