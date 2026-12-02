import { defineConfig } from "@playwright/test";
import base from "./playwright.r12d.config";
const port = Number(process.env.SF_E2E_PORT);
if (!Number.isInteger(port) || port < 1024 || port > 65535 || [8080, 8081, 8082, 8083].includes(port)) throw new Error("R13d requires a random, unreserved port");
export default defineConfig({ ...base, testDir: "./e2e-r13d", outputDir: "../.cache/r13d/playwright" });
