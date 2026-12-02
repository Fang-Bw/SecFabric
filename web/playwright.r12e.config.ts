import { defineConfig } from "@playwright/test";
import base from "./playwright.r12d.config";

export default defineConfig({
  ...base,
  testDir: "./e2e-r12e",
  outputDir: "../.cache/r12e/playwright",
});
